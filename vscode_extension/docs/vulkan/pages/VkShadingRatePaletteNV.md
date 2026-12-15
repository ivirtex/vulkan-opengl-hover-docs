[**VkShadingRatePaletteNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteNV.html) — Structure specifying a single shading rate palette

The `VkShadingRatePaletteNV` structure specifies the contents of a single shading rate image palette and is defined as:

```c
// Provided by VK_NV_shading_rate_image
typedef struct VkShadingRatePaletteNV {
    uint32_t shadingRatePaletteEntryCount;
    const VkShadingRatePaletteEntryNV* pShadingRatePaletteEntries;
} VkShadingRatePaletteNV;
```

## Members

- `shadingRatePaletteEntryCount` specifies the number of entries in the shading rate image palette.
- `pShadingRatePaletteEntries` is a pointer to an array of [VkShadingRatePaletteEntryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteEntryNV.html) enums defining the shading rate for each palette entry.

### Valid Usage

- `shadingRatePaletteEntryCount` **must** be between `1` and `VkPhysicalDeviceShadingRateImagePropertiesNV`::`shadingRatePaletteSize`, inclusive

## See Also

[VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html), [VkPipelineViewportShadingRateImageStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportShadingRateImageStateCreateInfoNV.html), [VkShadingRatePaletteEntryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteEntryNV.html), [vkCmdSetViewportShadingRatePaletteNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportShadingRatePaletteNV.html)
