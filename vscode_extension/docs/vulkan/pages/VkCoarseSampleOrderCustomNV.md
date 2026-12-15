[**VkCoarseSampleOrderCustomNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleOrderCustomNV.html) — Structure specifying parameters controlling shading rate image usage

The `VkCoarseSampleOrderCustomNV` structure is defined as:

```c
// Provided by VK_NV_shading_rate_image
typedef struct VkCoarseSampleOrderCustomNV {
    VkShadingRatePaletteEntryNV shadingRate;
    uint32_t sampleCount;
    uint32_t sampleLocationCount;
    const VkCoarseSampleLocationNV* pSampleLocations;
} VkCoarseSampleOrderCustomNV;
```

## Members

- `shadingRate` is a shading rate palette entry that identifies the fragment width and height for the combination of fragment area and per-pixel coverage sample count to control.
- `sampleCount` identifies the per-pixel coverage sample count for the combination of fragment area and coverage sample count to control.
- `sampleLocationCount` specifies the number of sample locations in the custom ordering.
- `pSampleLocations` is a pointer to an array of [VkCoarseSampleLocationNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleLocationNV.html) structures specifying the location of each sample in the custom ordering.

## Description

The `VkCoarseSampleOrderCustomNV` structure is used with a coverage sample ordering type of [VK\_COARSE\_SAMPLE\_ORDER\_TYPE\_CUSTOM\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleOrderTypeNV.html) to specify the order of coverage samples for one combination of fragment width, fragment height, and coverage sample count.

When using a custom sample ordering, element *j* in `pSampleLocations` specifies a specific pixel location and [sample index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) that corresponds to [coverage index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) *j* in the multi-pixel fragment.

### Valid Usage

- `shadingRate` **must** be a shading rate that generates fragments with more than one pixel
- `sampleCount` **must** correspond to a sample count enumerated in [VkSampleCountFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlags.html) whose corresponding bit is set in [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`framebufferNoAttachmentsSampleCounts`
- `sampleLocationCount` **must** be equal to the product of `sampleCount`, the fragment width for `shadingRate`, and the fragment height for `shadingRate`
- `sampleLocationCount` **must** be less than or equal to the value of `VkPhysicalDeviceShadingRateImagePropertiesNV`::`shadingRateMaxCoarseSamples`
- The array `pSampleLocations` **must** contain exactly one entry for every combination of valid values for `pixelX`, `pixelY`, and `sample` in the structure [VkCoarseSampleOrderCustomNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleOrderCustomNV.html)

## See Also

[VK\_NV\_shading\_rate\_image](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shading_rate_image.html), [VkCoarseSampleLocationNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoarseSampleLocationNV.html), [VkPipelineViewportCoarseSampleOrderStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportCoarseSampleOrderStateCreateInfoNV.html), [VkShadingRatePaletteEntryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShadingRatePaletteEntryNV.html), [vkCmdSetCoarseSampleOrderNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoarseSampleOrderNV.html)
