[**VkPipelineViewportShadingRateImageStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportShadingRateImageStateCreateInfoNV.html) — Structure specifying parameters controlling shading rate image usage

If the `pNext` chain of [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html) includes a `VkPipelineViewportShadingRateImageStateCreateInfoNV` structure, then that structure includes parameters controlling the shading rate.

The `VkPipelineViewportShadingRateImageStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_shading_rate_image
typedef struct VkPipelineViewportShadingRateImageStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkBool32 shadingRateImageEnable;
    uint32_t viewportCount;
    const VkShadingRatePaletteNV* pShadingRatePalettes;
} VkPipelineViewportShadingRateImageStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `shadingRateImageEnable` specifies whether shading rate image and palettes are used during rasterization.
- `viewportCount` specifies the number of per-viewport palettes used to translate values stored in shading rate images.
- `pShadingRatePalettes` is a pointer to an array of [VkShadingRatePaletteNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteNV.html) structures defining the palette for each viewport. If the shading rate palette state is dynamic, this member is ignored.

## Description

If this structure is not present, `shadingRateImageEnable` is considered to be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), and the shading rate image and palettes are not used.

### Valid Usage

- If the [`multiViewport`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiViewport) feature is not enabled, `viewportCount` **must** be `0` or `1`
- `viewportCount` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxViewports`
- If `shadingRateImageEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `viewportCount` **must** be greater than or equal to the `viewportCount` member of [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html)

## See Also

[VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkShadingRatePaletteNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
