[**vkAntiLagUpdateAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAntiLagUpdateAMD.html) — Provide information to reduce latency

To lower latency, call:

```c
// Provided by VK_AMD_anti_lag
void vkAntiLagUpdateAMD(
    VkDevice device,
    const VkAntiLagDataAMD* pData);
```

## Parameters

- `device` is the logical device.
- `pData` is a pointer to a [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html) structure containing latency reduction parameters.

## Description

This command should be executed immediately before the application processes user input. If `pData` is not `NULL` and [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html)::`pPresentationInfo` is not `NULL`, this command **should** be executed again before [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html), with `pPresentationInfo` set to matching values.

### Valid Usage

- The [`antiLag`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-antiLag) feature **must** be enabled

## See Also

[VK\_AMD\_anti\_lag](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html), [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
