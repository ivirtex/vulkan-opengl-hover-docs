[**vkGetPhysicalDeviceSurfaceCapabilities2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html) — Reports capabilities of a surface on a physical device

To query the basic capabilities of a surface defined by the core or extensions, call:

```c
// Provided by VK_KHR_get_surface_capabilities2
VkResult vkGetPhysicalDeviceSurfaceCapabilities2KHR(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceSurfaceInfo2KHR* pSurfaceInfo,
    VkSurfaceCapabilities2KHR* pSurfaceCapabilities);
```

## Parameters

- `physicalDevice` is the physical device that will be associated with the swapchain to be created, as described for [vkCreateSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html).
- `pSurfaceInfo` is a pointer to a [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html) structure describing the surface and other fixed parameters that would be consumed by [vkCreateSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html).
- `pSurfaceCapabilities` is a pointer to a [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html) structure in which the capabilities are returned.

## Description

`vkGetPhysicalDeviceSurfaceCapabilities2KHR` behaves similarly to [vkGetPhysicalDeviceSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilitiesKHR.html), with the ability to specify extended inputs via chained input structures, and to return extended information via chained output structures.

### Valid Usage

- If the `VK_GOOGLE_surfaceless_query` extension is not enabled, `pSurfaceInfo->surface` **must** be a valid [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle
- If `pSurfaceInfo->surface` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `pSurfaceInfo->surface` **must** be supported by `physicalDevice`, as reported by [vkGetPhysicalDeviceSurfaceSupportKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceSupportKHR.html) or an equivalent platform-specific mechanism

<!--THE END-->

- If a [VkSurfaceCapabilitiesFullScreenExclusiveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesFullScreenExclusiveEXT.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, a [VkSurfaceFullScreenExclusiveWin32InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveWin32InfoEXT.html) structure **must** be included in the `pNext` chain of `pSurfaceInfo`
- If a [VkSurfacePresentModeCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityKHR.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, a [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) structure **must** be included in the `pNext` chain of `pSurfaceInfo`
- If a [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, a [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) structure **must** be included in the `pNext` chain of `pSurfaceInfo`
- If a [VkSurfacePresentModeCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityKHR.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, `pSurfaceInfo->surface` **must** be a valid [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle
- If a [VkSurfacePresentScalingCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesKHR.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, `pSurfaceInfo->surface` **must** be a valid [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle
- If a [VkSwapchainFlagsSurfaceCapabilitiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainFlagsSurfaceCapabilitiesEXT.html) structure is included in the `pNext` chain of `pSurfaceCapabilities`, `pSurfaceInfo->surface` **must** be a valid [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) handle

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_get\_surface\_capabilities2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_surface_capabilities2.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html), [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html)
