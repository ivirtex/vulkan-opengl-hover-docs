[**VkSurfaceFormat2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormat2KHR.html) — Structure describing a supported swapchain format tuple

The `VkSurfaceFormat2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_surface_capabilities2
typedef struct VkSurfaceFormat2KHR {
    VkStructureType sType;
    void* pNext;
    VkSurfaceFormatKHR surfaceFormat;
} VkSurfaceFormat2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `surfaceFormat` is a [VkSurfaceFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormatKHR.html) structure describing a format-color space pair that is compatible with the specified surface.

## Description

If the [`imageCompressionControlSwapchain`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-imageCompressionControlSwapchain) feature is supported and a [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) structure is included in the `pNext` chain of this structure, then it will be filled with the compression properties that are supported for the `surfaceFormat`.

### Valid Usage

- If the `VK_EXT_image_compression_control_swapchain` extension is not supported, the `pNext` chain **must** not include an [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html) structure

## See Also

[VK\_KHR\_get\_surface\_capabilities2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_surface_capabilities2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormatKHR.html), [vkGetPhysicalDeviceSurfaceFormats2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormats2KHR.html)
