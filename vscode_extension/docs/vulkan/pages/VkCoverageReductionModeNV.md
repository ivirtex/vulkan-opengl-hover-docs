[**VkCoverageReductionModeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html) — Specify the coverage reduction mode

Possible values of [VkPipelineCoverageReductionStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageReductionStateCreateInfoNV.html)::`coverageReductionMode`, specifying how color sample coverage is generated from pixel coverage, are:

```c
// Provided by VK_NV_coverage_reduction_mode
typedef enum VkCoverageReductionModeNV {
    VK_COVERAGE_REDUCTION_MODE_MERGE_NV = 0,
    VK_COVERAGE_REDUCTION_MODE_TRUNCATE_NV = 1,
} VkCoverageReductionModeNV;
```

## Description

- [VK\_COVERAGE\_REDUCTION\_MODE\_MERGE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html) specifies that each color sample will be associated with an implementation-dependent subset of samples in the pixel coverage. If any of those associated samples are covered, the color sample is covered.
- [VK\_COVERAGE\_REDUCTION\_MODE\_TRUNCATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html) specifies that for color samples present in the color attachments, a color sample is covered if the pixel coverage sample with the same [sample index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) i is covered; other pixel coverage samples are discarded.

## See Also

[VK\_NV\_coverage\_reduction\_mode](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_coverage_reduction_mode.html), [VkFramebufferMixedSamplesCombinationNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferMixedSamplesCombinationNV.html), [VkPipelineCoverageReductionStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageReductionStateCreateInfoNV.html), [vkCmdSetCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCoverageReductionModeNV.html)
