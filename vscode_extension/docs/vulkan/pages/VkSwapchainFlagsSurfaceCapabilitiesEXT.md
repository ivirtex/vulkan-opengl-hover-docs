[**VkSwapchainFlagsSurfaceCapabilitiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainFlagsSurfaceCapabilitiesEXT.html) — Structure describing supported swapchain create flags for a surface

The `VkSwapchainFlagsSurfaceCapabilitiesEXT` structure is defined as:

```c
// Provided by VK_EXT_multisampled_render_to_swapchain
typedef struct VkSwapchainFlagsSurfaceCapabilitiesEXT {
    VkStructureType sType;
    void* pNext;
    VkSwapchainCreateFlagsKHR swapchainSupportedFlags;
} VkSwapchainFlagsSurfaceCapabilitiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `swapchainSupportedFlags` is a bitmask of [VkSwapchainCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagsKHR.html) representing the supported flags in [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) when creating a swapchain for the surface on the specified device. If a [VkSurfacePresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeKHR.html) structure is included in the `pNext` chain of `pSurfaceInfo` in [vkGetPhysicalDeviceSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2KHR.html), this value represents the supported flags for the specified present mode and those compatible with it as returned in [VkSurfacePresentModeCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityKHR.html).

## See Also

[VK\_EXT\_multisampled\_render\_to\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multisampled_render_to_swapchain.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSwapchainCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagsKHR.html)
