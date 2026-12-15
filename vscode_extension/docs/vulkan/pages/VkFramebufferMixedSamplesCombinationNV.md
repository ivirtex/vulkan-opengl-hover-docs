[**VkFramebufferMixedSamplesCombinationNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferMixedSamplesCombinationNV.html) — Structure specifying a supported sample count combination

The `VkFramebufferMixedSamplesCombinationNV` structure is defined as:

```c
// Provided by VK_NV_coverage_reduction_mode
typedef struct VkFramebufferMixedSamplesCombinationNV {
    VkStructureType sType;
    void* pNext;
    VkCoverageReductionModeNV coverageReductionMode;
    VkSampleCountFlagBits rasterizationSamples;
    VkSampleCountFlags depthStencilSamples;
    VkSampleCountFlags colorSamples;
} VkFramebufferMixedSamplesCombinationNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `coverageReductionMode` is a [VkCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html) value specifying the coverage reduction mode.
- `rasterizationSamples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) specifying the number of rasterization samples in the supported combination.
- `depthStencilSamples` specifies the number of samples in the depth stencil attachment in the supported combination. A value of 0 indicates the combination does not have a depth stencil attachment.
- `colorSamples` specifies the number of color samples in a color attachment in the supported combination. A value of 0 indicates the combination does not have a color attachment.

## See Also

[VK\_NV\_coverage\_reduction\_mode](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_coverage_reduction_mode.html), [VkCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkSampleCountFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceSupportedFramebufferMixedSamplesCombinationsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSupportedFramebufferMixedSamplesCombinationsNV.html)
