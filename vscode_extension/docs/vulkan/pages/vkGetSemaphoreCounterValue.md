[**vkGetSemaphoreCounterValue**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreCounterValue.html) — Query the current state of a timeline semaphore

To query the current counter value of a semaphore created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html) from the host, call:

```c
// Provided by VK_VERSION_1_2
VkResult vkGetSemaphoreCounterValue(
    VkDevice device,
    VkSemaphore semaphore,
    uint64_t* pValue);
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to vkGetSemaphoreCounterValue
VkResult vkGetSemaphoreCounterValueKHR(
    VkDevice device,
    VkSemaphore semaphore,
    uint64_t* pValue);
```

## Parameters

- `device` is the logical device that owns the semaphore.
- `semaphore` is the handle of the semaphore to query.
- `pValue` is a pointer to a 64-bit integer value in which the current counter value of the semaphore is returned.

## Description

> If a [queue submission](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission) command is pending execution, then the value returned by this command **may** immediately be out of date.

### Valid Usage

- `semaphore` **must** have been created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html)
