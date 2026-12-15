[**VkSurfaceFormatKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormatKHR.html) — Structure describing a supported swapchain format-color space pair

The `VkSurfaceFormatKHR` structure is defined as:

> This functionality is superseded by [VK\_KHR\_get\_surface\_capabilities2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_surface_capabilities2.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdsc2) for more information.

```c
// Provided by VK_KHR_surface
typedef struct VkSurfaceFormatKHR {
    VkFormat           format;
    VkColorSpaceKHR    colorSpace;
} VkSurfaceFormatKHR;
```

## Members

- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) that is compatible with the specified surface.
- `colorSpace` is a presentation [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html) that is compatible with the surface.

## See Also

[VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html), [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkSurfaceFormat2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormat2KHR.html), [vkGetPhysicalDeviceSurfaceFormatsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormatsKHR.html)
