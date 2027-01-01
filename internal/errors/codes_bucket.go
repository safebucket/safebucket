package apierrors

const (
	CodeFileUploadInProgress = "FILE_UPLOAD_IN_PROGRESS"
	CodeBucketNotFound       = "BUCKET_NOT_FOUND"
	CodeLastBucketOwner      = "LAST_BUCKET_OWNER"
)

const (
	CodeSharingDisabledForProvider = "SHARING_DISABLED_FOR_PROVIDER"
	CodeSharingDomainNotAllowed    = "SHARING_DOMAIN_NOT_ALLOWED"
)

const (
	CodeFileNotFound                = "FILE_NOT_FOUND"
	CodeFileNotInTrash              = "FILE_NOT_IN_TRASH"
	CodeFileNotInStorage            = "FILE_NOT_IN_STORAGE"
	CodeFileNameConflict            = "FILE_NAME_CONFLICT"
	CodeFileVersionNotFound         = "FILE_VERSION_NOT_FOUND"
	CodeFileVersionNotRestorable    = "FILE_VERSION_NOT_RESTORABLE"
	CodeFileVersionNotDeletable     = "FILE_VERSION_NOT_DELETABLE"
	CodeFileVersionIsCurrent        = "FILE_VERSION_IS_CURRENT"
	CodeFileExpired                 = "FILE_EXPIRED"
	CodeCannotDownloadTrashed       = "CANNOT_DOWNLOAD_TRASHED_FILE"
	CodeInvalidFileStatusTransition = "INVALID_FILE_STATUS_TRANSITION"
	CodeInvalidStatus               = "INVALID_STATUS"
	CodeMaxUploadsReached           = "MAX_UPLOADS_REACHED"
	CodeMultipartSizeMismatch       = "MULTIPART_SIZE_MISMATCH"
	CodeMultipartCompleteFailed     = "MULTIPART_COMPLETE_FAILED"
)

const (
	CodeFolderNotFound           = "FOLDER_NOT_FOUND"
	CodeFolderAlreadyExists      = "FOLDER_ALREADY_EXISTS"
	CodeFolderNotInTrash         = "FOLDER_NOT_IN_TRASH"
	CodeFolderRestoreInProgress  = "FOLDER_RESTORE_IN_PROGRESS"
	CodeFolderTrashInProgress    = "FOLDER_TRASH_IN_PROGRESS"
	CodeFolderNameConflict       = "FOLDER_NAME_CONFLICT"
	CodeParentFolderNameConflict = "PARENT_FOLDER_NAME_CONFLICT"
	CodeParentFolderNotFound     = "PARENT_FOLDER_NOT_FOUND"
	CodeInvalidMoveTarget        = "INVALID_MOVE_TARGET"
	CodeFolderTrashExpired       = "FOLDER_TRASH_EXPIRED"
)

const (
	CodeItemAlreadyTrashed = "ITEM_ALREADY_TRASHED"
	CodeItemNotTrashable   = "ITEM_NOT_TRASHABLE"
	CodeItemNotFound       = "ITEM_NOT_FOUND"
	CodeItemNotMovable     = "ITEM_NOT_MOVABLE"
	CodeNameConflict       = "NAME_CONFLICT"
)
