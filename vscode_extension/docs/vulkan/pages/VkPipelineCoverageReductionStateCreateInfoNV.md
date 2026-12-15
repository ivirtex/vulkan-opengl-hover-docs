[**VkPipelineCoverageReductionStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageReductionStateCreateInfoNV.html) — Structure specifying parameters controlling coverage reduction

The `VkPipelineCoverageReductionStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_coverage_reduction_mode
typedef struct VkPipelineCoverageReductionStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineCoverageReductionStateCreateFlagsNV flags;
    VkCoverageReductionModeNV coverageReductionMode;
} VkPipelineCoverageReductionStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `coverageReductionMode` is a [VkCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html) value controlling how color sample coverage is generated from pixel coverage.

## Description

If this structure is not included in the `pNext` chain, or if the extension is not enabled, the default coverage reduction mode is inferred as follows:

- If the `VK_NV_framebuffer_mixed_samples` extension is enabled, then it is as if the `coverageReductionMode` is [VK\_COVERAGE\_REDUCTION\_MODE\_MERGE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html).
- If the `VK_AMD_mixed_attachment_samples` extension is enabled, then it is as if the `coverageReductionMode` is [VK\_COVERAGE\_REDUCTION\_MODE\_TRUNCATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html).
- If both `VK_NV_framebuffer_mixed_samples` and `VK_AMD_mixed_attachment_samples` are enabled, then the default coverage reduction mode is implementation-dependent.

## See Also

[VK\_NV\_coverage\_reduction\_mode](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_coverage_reduction_mode.html), [VkCoverageReductionModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html), [VkPipelineCoverageReductionStateCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageReductionStateCreateFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
