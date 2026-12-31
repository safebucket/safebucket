package activity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/safebucket/safebucket/internal/models"

	"github.com/safebucket/safebucket/internal/configuration"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

const (
	lokiPushURI   = "/loki/api/v1/push"
	lokiSearchURI = "/loki/api/v1/query_range"
)

type LokiBody struct {
	Streams []StreamEntry `json:"streams"`
}

type StreamEntry struct {
	Stream map[string]string `json:"stream"`
	Values []RawLogValue     `json:"values"`
}

type LokiQueryResponse struct {
	Data struct {
		Result []LokiResult `json:"result"`
	} `json:"data"`
}

type LokiResult struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

type RawLogValue [3]interface{}

type LokiMatrixResponse struct {
	Data struct {
		ResultType string             `json:"resultType"`
		Result     []LokiMatrixResult `json:"result"`
	} `json:"data"`
}

type LokiMatrixResult struct {
	Metric map[string]string `json:"metric"`
	Values [][]interface{}   `json:"values"`
}

type LokiClient struct {
	Client    *resty.Client
	pushURL   string
	searchURL string
}

func (s *LokiClient) Close() error {
	return nil
}

func (s *LokiClient) Send(activities ...models.Activity) error {
	if len(activities) == 0 {
		return nil
	}

	lokiBody := LokiBody{Streams: make([]StreamEntry, 0, len(activities))}
	for _, activity := range activities {
		stream, err := createLokiStream(activity)
		if err != nil {
			return err
		}
		lokiBody.Streams = append(lokiBody.Streams, stream)
	}

	resp, err := s.Client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(lokiBody).
		Post(s.pushURL)
	if err != nil {
		zap.L().Error("Failed to send data to loki ", zap.Any("error", err))
		return err
	}

	if resp.StatusCode() != 204 {
		zap.L().Error("Failed to send data to loki ",
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", string(resp.Body())))

		if resp.StatusCode() >= http.StatusBadRequest && resp.StatusCode() < http.StatusInternalServerError &&
			resp.StatusCode() != http.StatusTooManyRequests && resp.StatusCode() != http.StatusRequestTimeout {
			return fmt.Errorf("%w: loki returned status %d: %s", ErrRejected, resp.StatusCode(), string(resp.Body()))
		}

		return fmt.Errorf("loki returned status %d: %s", resp.StatusCode(), string(resp.Body()))
	}

	return nil
}

func (s *LokiClient) Search(
	searchCriteria map[string][]string,
	start, end time.Time,
	limit int,
) ([]map[string]interface{}, error) {
	query := generateSearchQuery(searchCriteria)

	params := map[string]string{
		"start":     strconv.FormatInt(start.UnixNano(), 10),
		"end":       strconv.FormatInt(end.UnixNano(), 10),
		"limit":     strconv.Itoa(limit + 1),
		"query":     query,
		"direction": "backward",
	}

	resp, err := s.Client.R().
		SetQueryParams(params).
		SetHeader("Accept", "application/json").
		Get(s.searchURL)
	if err != nil {
		zap.L().Error("Failed to query Loki", zap.Any("error", err))
		return []map[string]interface{}{}, err
	}

	if resp.StatusCode() != 200 {
		zap.L().Error("Failed to query data from loki",
			zap.String("query", query),
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", string(resp.Body())),
			zap.Error(err),
		)
		return []map[string]interface{}{}, fmt.Errorf(
			"unexpected status code: %d",
			resp.StatusCode(),
		)
	}

	var parsedResp LokiQueryResponse
	if err = json.Unmarshal(resp.Body(), &parsedResp); err != nil {
		zap.L().Error("Failed to parse Loki response",
			zap.String("query", query),
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", string(resp.Body())),
			zap.Error(err),
		)
		return []map[string]interface{}{}, err
	}

	var activity []map[string]interface{}
	for _, result := range parsedResp.Data.Result {
		for _, log := range result.Values {
			entry := map[string]interface{}{
				"domain":              result.Stream["domain"],
				"user_id":             result.Stream["user_id"],
				"action":              result.Stream["action"],
				"object_type":         result.Stream["object_type"],
				"bucket_id":           result.Stream["bucket_id"],
				"file_id":             result.Stream["file_id"],
				"folder_id":           result.Stream["folder_id"],
				"share_id":            result.Stream["share_id"],
				"bucket_member_email": result.Stream["bucket_member_email"],
				"team_id":             result.Stream["team_id"],
				"team_name":           result.Stream["team_name"],
				"team_member_email":   result.Stream["team_member_email"],
				"version":             result.Stream["version"],
				"timestamp":           log[0],
			}
			if changedFields, ok := result.Stream[models.ActivityChangedFieldsKey]; ok {
				entry[models.ActivityChangedFieldsKey] = changedFields
			}

			var logLineData map[string]interface{}
			if err = json.Unmarshal([]byte(log[1]), &logLineData); err != nil {
				zap.L().Error("Failed to unmarshal log line data from Loki",
					zap.Error(err),
					zap.String("log_line_str", log[1]))
				return activity, err
			}

			if message, ok := logLineData["message"]; ok {
				entry["message"] = message
			}
			if object, ok := logLineData["object"]; ok {
				entry["object"] = object
			}
			if changes, ok := logLineData["changes"]; ok {
				entry["changes"] = changes
			}

			activity = append(activity, entry)
		}
	}

	return activity, nil
}

func (s *LokiClient) CountByHour(searchCriteria map[string][]string, days int) ([]models.TimeSeriesPoint, error) {
	baseQuery := generateSearchQuery(searchCriteria)
	countQuery := fmt.Sprintf("sum(count_over_time(%s[1h]))", baseQuery)

	endTime := time.Now().UTC().Truncate(time.Hour)
	startTime := endTime.Add(-time.Duration(days) * 24 * time.Hour)

	params := map[string]string{
		"query": countQuery,
		"start": strconv.FormatInt(startTime.Unix(), 10),
		"end":   strconv.FormatInt(endTime.Unix(), 10),
		"step":  "1h",
	}

	zap.L().Debug("Search query", zap.String("query", countQuery), zap.Any("params", params))

	resp, err := s.Client.R().
		SetQueryParams(params).
		SetHeader("Accept", "application/json").
		Get(s.searchURL)
	if err != nil {
		zap.L().Error("Failed to query Loki for count by day", zap.Any("error", err))
		return nil, err
	}

	if resp.StatusCode() != 200 {
		zap.L().Error("Failed to get count by day from Loki",
			zap.String("query", countQuery),
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", string(resp.Body())),
		)
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode())
	}

	var parsedResp LokiMatrixResponse
	if err = json.Unmarshal(resp.Body(), &parsedResp); err != nil {
		zap.L().Error("Failed to parse Loki matrix response",
			zap.String("query", countQuery),
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", string(resp.Body())),
			zap.Error(err),
		)
		return nil, err
	}

	if len(parsedResp.Data.Result) == 0 {
		return []models.TimeSeriesPoint{}, nil
	}

	values := parsedResp.Data.Result[0].Values
	result := make([]models.TimeSeriesPoint, 0, len(values))
	for _, value := range values {
		if len(value) < 2 {
			continue
		}

		timestamp, ok := value[0].(float64)
		if !ok {
			continue
		}

		countStr, ok := value[1].(string)
		if !ok {
			continue
		}

		count, err2 := strconv.ParseInt(countStr, 10, 64)
		if err2 != nil {
			continue
		}

		// Loki returns the END of the bucket as timestamp; subtract 1 hour to get the bucket start.
		bucketStart := time.Unix(int64(timestamp), 0).UTC().Add(-time.Hour)

		result = append(result, models.TimeSeriesPoint{
			Timestamp: bucketStart.Format(time.RFC3339),
			Count:     count,
		})
	}

	slices.SortFunc(result, func(a, b models.TimeSeriesPoint) int {
		return strings.Compare(a.Timestamp, b.Timestamp)
	})

	return result, nil
}

func NewLokiClient(config models.ActivityConfiguration) IActivityLogger {
	client := resty.New()
	client.SetRetryCount(5).
		SetRetryWaitTime(3 * time.Second).
		SetRetryMaxWaitTime(20 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			if err != nil {
				zap.L().Debug("Retrying due to network error", zap.Error(err))
				return true
			}

			if r.StatusCode() >= 500 {
				zap.L().Debug("Retrying due to server error",
					zap.Int("statusCode", r.StatusCode()),
					zap.String("status", r.Status()))
				return true
			}

			if r.StatusCode() == 429 || r.StatusCode() == 408 {
				zap.L().Debug("Retrying due to rate limiting or timeout",
					zap.Int("statusCode", r.StatusCode()),
					zap.String("status", r.Status()))
				return true
			}
			return false
		})

	return &LokiClient{
		Client:    client,
		pushURL:   fmt.Sprintf("%s%s", config.Loki.Endpoint, lokiPushURI),
		searchURL: fmt.Sprintf("%s%s", config.Loki.Endpoint, lokiSearchURI),
	}
}

func generateSearchQuery(searchCriteria map[string][]string) string {
	labels, metadata := lokiLabels(searchCriteria)

	formattedLabels := generateORCriteria(labels)
	formattedMetadata := generateORCriteria(metadata)

	query := fmt.Sprintf("{%s}", strings.Join(formattedLabels, ", "))

	if len(formattedMetadata) > 0 {
		query = fmt.Sprintf("%s | %s", query, strings.Join(formattedMetadata, " | "))
	}

	return query
}

func generateORCriteria(criteria map[string][]string) []string {
	var formattedCriteria []string
	for key, value := range criteria {
		joinedValue := strings.Join(value, "|")
		formattedCriteria = append(formattedCriteria, fmt.Sprintf("%s=~\"%s\"", key, joinedValue))
	}

	return formattedCriteria
}

func createLokiStream(activity models.Activity) (StreamEntry, error) {
	labels, metadata := lokiLabels(activity.Fields())
	labels["service_name"] = configuration.AppName

	logLine := map[string]interface{}{
		"message": activity.Message,
	}

	if isAuthorizedObject(activity.Filter.Fields.ObjectType) {
		logLine["object"] = activity.Object
	}
	if len(activity.Changes) > 0 {
		logLine["changes"] = activity.Changes
	}

	logLineJSON, err := json.Marshal(logLine)
	if err != nil {
		zap.L().Error("Failed to marshal log line", zap.Error(err))
		return StreamEntry{}, err
	}

	entry := RawLogValue{activity.Filter.Timestamp, string(logLineJSON), metadata}

	return StreamEntry{
		Stream: labels,
		Values: []RawLogValue{entry},
	}, nil
}

var lokiLabelSet = func() map[string]bool {
	m := map[string]bool{}
	t := reflect.TypeOf(models.ActivityFields{})
	for i := range t.NumField() {
		f := t.Field(i)
		jsonTag := f.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		if lokiTag := f.Tag.Get("loki"); lokiTag == "label" {
			m[jsonTag] = true
		}
	}
	return m
}()

func lokiLabels[T any](fields map[string]T) (map[string]T, map[string]T) {
	labels := make(map[string]T)
	metadata := make(map[string]T)
	for key, value := range fields {
		if lokiLabelSet[key] {
			labels[key] = value
		} else {
			metadata[key] = value
		}
	}
	return labels, metadata
}
