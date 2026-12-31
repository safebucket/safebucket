// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const { apiPost, apiDelete, uploadToStorage } = vi.hoisted(() => ({
  apiPost: vi.fn(),
  apiDelete: vi.fn(),
  uploadToStorage: vi.fn(),
}));

vi.mock("@/lib/api", () => ({
  api: { post: apiPost, delete: apiDelete },
}));

vi.mock("@/components/upload/helpers/upload-engine", () => ({
  uploadToStorage,
}));

vi.mock("@/lib/utils", () => ({
  generateRandomString: () => "upload-1",
}));

import { useUploadContext } from "@/components/upload/hooks/useUploadContext";
import { UploadProvider } from "../UploadProvider";

const createWrapper = () => {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <UploadProvider>{children}</UploadProvider>
    </QueryClientProvider>
  );
};

describe("UploadProvider cleanup", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    apiPost.mockResolvedValue({
      id: "file-1",
      version_id: "version-1",
      method: "post",
      url: "https://storage.test/upload",
      body: [],
    });
    apiDelete.mockResolvedValue(null);
    uploadToStorage.mockRejectedValue(new Error("storage upload failed"));
  });

  it("deletes the created upload target when the storage upload fails", async () => {
    const { result } = renderHook(() => useUploadContext(), {
      wrapper: createWrapper(),
    });

    act(() => {
      result.current.startUpload(
        [new File(["x"], "a.txt")],
        "bucket-1",
        undefined,
        null,
      );
    });

    await waitFor(() => {
      expect(result.current.uploads[0]?.status).toBe("error");
    });

    expect(apiDelete).toHaveBeenCalledWith(
      "/buckets/bucket-1/files/file-1/versions/version-1",
    );
  });
});
