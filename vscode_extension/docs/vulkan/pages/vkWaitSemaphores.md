[**vkWaitSemaphores**](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphores.html) — Wait for timeline semaphores on the host

To wait for a set of semaphores created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html) to reach particular counter values on the host, call:

```c
// Provided by VK_VERSION_1_2
VkResult vkWaitSemaphores(
    VkDevice device,
    const VkSemaphoreWaitInfo* pWaitInfo,
    uint64_t timeout);
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to vkWaitSemaphores
VkResult vkWaitSemaphoresKHR(
    VkDevice device,
    const VkSemaphoreWaitInfo* pWaitInfo,
    uint64_t timeout);
```

## Parameters

- `device` is the logical device that owns the semaphores.
- `pWaitInfo` is a pointer to a [VkSemaphoreWaitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfo.html) structure containing information about the wait condition.
- `timeout` is the timeout period in units of nanoseconds. `timeout` is adjusted to the closest value allowed by the implementation-dependent timeout accuracy, which **may** be substantially longer than one nanosecond, and **may** be longer than the requested period.

## Description

If the condition is satisfied when `vkWaitSemaphores` is called, then `vkWaitSemaphores` returns immediately. If the condition is not satisfied at the time `vkWaitSemaphores` is called, then `vkWaitSemaphores` will block and wait until the condition is satisfied or the `timeout` has expired, whichever is sooner.

If `timeout` is zero, then `vkWaitSemaphores` does not wait, but simply returns information about the current state of the semaphores. [VK\_TIMEOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned in this case if the condition is not satisfied, even though no actual wait was performed.

If the condition is satisfied before the `timeout` has expired, `vkWaitSemaphores` returns [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Otherwise, `vkWaitSemaphores` returns [VK\_TIMEOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) after the `timeout` has expired.

If device loss occurs (see [Lost Device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device)) before the timeout has expired, `vkWaitSemaphores` **must** return in finite time with either [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) or [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Return Codes

On success, this command returns

`VK_SUCCESS`, `VK_TIMEOUT`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSemaphoreWaitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfo.html)
