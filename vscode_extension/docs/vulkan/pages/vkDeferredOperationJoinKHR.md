[**vkDeferredOperationJoinKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) — Assign a thread to a deferred operation

To assign a thread to a deferred operation, call:

```c
// Provided by VK_KHR_deferred_host_operations
VkResult vkDeferredOperationJoinKHR(
    VkDevice device,
    VkDeferredOperationKHR operation);
```

## Parameters

- `device` is the device which owns `operation`.
- `operation` is the deferred operation that the calling thread should work on.

## Description

The `vkDeferredOperationJoinKHR` command will execute a portion of the deferred operation on the calling thread.

The return value will be one of the following:

- A return value of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) indicates that `operation` is complete. The application **should** use [vkGetDeferredOperationResultKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeferredOperationResultKHR.html) to retrieve the result of `operation`.
- A return value of [VK\_THREAD\_DONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) indicates that the deferred operation is not complete, but there is no work remaining to assign to threads. Future calls to [vkDeferredOperationJoinKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) are not necessary and will simply harm performance. This situation **may** occur when other threads executing [vkDeferredOperationJoinKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) are about to complete `operation`, and the implementation is unable to partition the workload any further.
- A return value of [VK\_THREAD\_IDLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) indicates that the deferred operation is not complete, and there is no work for the thread to do at the time of the call. This situation **may** occur if the operation encounters a temporary reduction in parallelism. By returning [VK\_THREAD\_IDLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), the implementation is signaling that it expects that more opportunities for parallelism will emerge as execution progresses, and that future calls to [vkDeferredOperationJoinKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) **can** be beneficial. In the meantime, the application **can** perform other work on the calling thread.

Implementations **must** guarantee forward progress by enforcing the following invariants:

1. If only one thread has invoked [vkDeferredOperationJoinKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) on a given operation, that thread **must** execute the operation to completion and return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).
2. If multiple threads have concurrently invoked [vkDeferredOperationJoinKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeferredOperationJoinKHR.html) on the same operation, then at least one of them **must** complete the operation and return [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Return Codes

On success, this command returns

`VK_SUCCESS`, `VK_THREAD_DONE_KHR`, `VK_THREAD_IDLE_KHR`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_deferred\_host\_operations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_deferred_host_operations.html), [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
