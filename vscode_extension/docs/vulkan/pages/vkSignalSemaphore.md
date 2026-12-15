[**vkSignalSemaphore**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSignalSemaphore.html) — Signal a timeline semaphore on the host

To signal a semaphore created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html) with a particular counter value, on the host, call:

```c
// Provided by VK_VERSION_1_2
VkResult vkSignalSemaphore(
    VkDevice device,
    const VkSemaphoreSignalInfo* pSignalInfo);
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to vkSignalSemaphore
VkResult vkSignalSemaphoreKHR(
    VkDevice device,
    const VkSemaphoreSignalInfo* pSignalInfo);
```

## Parameters

- `device` is the logical device that owns the semaphore.
- `pSignalInfo` is a pointer to a [VkSemaphoreSignalInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSignalInfo.html) structure containing information about the signal operation.

## Description

When `vkSignalSemaphore` is executed on the host, it defines and immediately executes a [*semaphore signal operation*](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) which sets the timeline semaphore to the given value.

The first synchronization scope is defined by the host execution model, but includes execution of `vkSignalSemaphore` on the host and anything that happened-before it.

The second synchronization scope is empty.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSemaphoreSignalInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSignalInfo.html)
