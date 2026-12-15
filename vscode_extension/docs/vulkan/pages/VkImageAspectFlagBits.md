[**VkImageAspectFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) — Bitmask specifying which aspects of an image are included in a view

Bits which **can** be set in an aspect mask to specify aspects of an image for purposes such as identifying a subresource, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkImageAspectFlagBits {
    VK_IMAGE_ASPECT_COLOR_BIT = 0x00000001,
    VK_IMAGE_ASPECT_DEPTH_BIT = 0x00000002,
    VK_IMAGE_ASPECT_STENCIL_BIT = 0x00000004,
    VK_IMAGE_ASPECT_METADATA_BIT = 0x00000008,
  // Provided by VK_VERSION_1_1
    VK_IMAGE_ASPECT_PLANE_0_BIT = 0x00000010,
  // Provided by VK_VERSION_1_1
    VK_IMAGE_ASPECT_PLANE_1_BIT = 0x00000020,
  // Provided by VK_VERSION_1_1
    VK_IMAGE_ASPECT_PLANE_2_BIT = 0x00000040,
  // Provided by VK_VERSION_1_3
    VK_IMAGE_ASPECT_NONE = 0,
  // Provided by VK_EXT_image_drm_format_modifier
    VK_IMAGE_ASPECT_MEMORY_PLANE_0_BIT_EXT = 0x00000080,
  // Provided by VK_EXT_image_drm_format_modifier
    VK_IMAGE_ASPECT_MEMORY_PLANE_1_BIT_EXT = 0x00000100,
  // Provided by VK_EXT_image_drm_format_modifier
    VK_IMAGE_ASPECT_MEMORY_PLANE_2_BIT_EXT = 0x00000200,
  // Provided by VK_EXT_image_drm_format_modifier
    VK_IMAGE_ASPECT_MEMORY_PLANE_3_BIT_EXT = 0x00000400,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_IMAGE_ASPECT_PLANE_0_BIT_KHR = VK_IMAGE_ASPECT_PLANE_0_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_IMAGE_ASPECT_PLANE_1_BIT_KHR = VK_IMAGE_ASPECT_PLANE_1_BIT,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_IMAGE_ASPECT_PLANE_2_BIT_KHR = VK_IMAGE_ASPECT_PLANE_2_BIT,
  // Provided by VK_KHR_maintenance4
    VK_IMAGE_ASPECT_NONE_KHR = VK_IMAGE_ASPECT_NONE,
} VkImageAspectFlagBits;
```

## Description

- [VK\_IMAGE\_ASPECT\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies no image aspect, or the image aspect is not applicable.
- [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies the color aspect.
- [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies the depth aspect.
- [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies the stencil aspect.
- [VK\_IMAGE\_ASPECT\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies the metadata aspect used for [sparse resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sparsememory) operations.
- [VK\_IMAGE\_ASPECT\_PLANE\_0\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies plane 0 of a *multi-planar* image format.
- [VK\_IMAGE\_ASPECT\_PLANE\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies plane 1 of a *multi-planar* image format.
- [VK\_IMAGE\_ASPECT\_PLANE\_2\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies plane 2 of a *multi-planar* image format.
- [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_0\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies *memory plane* 0.
- [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_1\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies *memory plane* 1.
- [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_2\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies *memory plane* 2.
- [VK\_IMAGE\_ASPECT\_MEMORY\_PLANE\_3\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifies *memory plane* 3.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBindImagePlaneMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImagePlaneMemoryInfo.html), [VkDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageMemoryRequirements.html), [VkExportMetalTextureInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalTextureInfoEXT.html), [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html), [VkImagePlaneMemoryRequirementsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePlaneMemoryRequirementsInfo.html), [VkImportMetalTextureInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalTextureInfoEXT.html)
