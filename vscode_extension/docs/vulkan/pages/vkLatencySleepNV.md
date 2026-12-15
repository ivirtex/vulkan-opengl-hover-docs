[**vkLatencySleepNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkLatencySleepNV.html) — Trigger low latency mode Sleep

To provide the synchronization primitive used to delay host CPU work for lower latency rendering, call:

```c
// Provided by VK_NV_low_latency2
VkResult vkLatencySleepNV(
    VkDevice device,
    VkSwapchainKHR swapchain,
    const VkLatencySleepInfoNV* pSleepInfo);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to delay associated CPU work for, based on the [frame attribution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution) rules.
- `pSleepInfo` is a pointer to a [VkLatencySleepInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepInfoNV.html) structure specifying the parameters of the latency sleep.

## Description

`vkLatencySleepNV` returns immediately. Applications **should** use [vkWaitSemaphores](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphores.html) with `pSleepInfo->signalSemaphore` to delay host CPU work. CPU work refers to application work done before presenting which includes but is not limited to: input sampling, simulation, command buffer recording, command buffer submission, and present submission. Applications **should** call this function before input sampling, and exactly once between presents.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkLatencySleepInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepInfoNV.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
