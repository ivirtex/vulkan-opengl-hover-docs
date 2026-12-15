[**vkGetFenceStatus**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceStatus.html) — Return the status of a fence

To query the status of a fence from the host, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkGetFenceStatus(
    VkDevice device,
    VkFence fence);
```

## Parameters

- `device` is the logical device that owns the fence.
- `fence` is the handle of the fence to query.

## Description

Upon success, `vkGetFenceStatus` returns the status of the fence object, with the following return codes:

| Status | Meaning |
|---|---|
| [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) | The fence specified by `fence` is signaled. |
| [VK\_NOT\_READY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) | The fence specified by `fence` is unsignaled. |
| [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) | The device has been lost. See [Lost Device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device). |

Table 1. Fence Object Status Codes

If a [queue submission](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission) command is pending execution, then the value returned by this command **may** immediately be out of date.

If the device has been lost (see [Lost Device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-lost-device)), `vkGetFenceStatus` **may** return any of the above status codes. If the device has been lost and `vkGetFenceStatus` is called repeatedly, it will eventually return either [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) or [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Return Codes

On success, this command returns

`VK_NOT_READY`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html)
