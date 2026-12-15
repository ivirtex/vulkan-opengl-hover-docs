[**VkPipelineCoverageModulationStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageModulationStateCreateInfoNV.html) — Structure specifying parameters controlling coverage modulation

As part of coverage reduction, fragment color values **can** also be modulated (multiplied) by a value that is a function of the fraction of covered rasterization samples associated with that color sample.

Pipeline state controlling coverage modulation is specified through the members of the `VkPipelineCoverageModulationStateCreateInfoNV` structure.

The `VkPipelineCoverageModulationStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_framebuffer_mixed_samples
typedef struct VkPipelineCoverageModulationStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineCoverageModulationStateCreateFlagsNV flags;
    VkCoverageModulationModeNV coverageModulationMode;
    VkBool32 coverageModulationTableEnable;
    uint32_t coverageModulationTableCount;
    const float* pCoverageModulationTable;
} VkPipelineCoverageModulationStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `coverageModulationMode` is a [VkCoverageModulationModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html) value controlling which color components are modulated.
- `coverageModulationTableEnable` controls whether the modulation factor is looked up from a table in `pCoverageModulationTable`.
- `coverageModulationTableCount` is the number of elements in `pCoverageModulationTable`.
- `pCoverageModulationTable` is a table of modulation factors containing a value for each number of covered samples.

## Description

If `coverageModulationTableEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then for each color sample the associated bits of the pixel coverage are counted and divided by the number of associated bits to produce a modulation factor R in the range (0,1] (a value of zero would have been killed due to a color coverage of 0). Specifically:

- N = value of `rasterizationSamples`
- M = value of [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html)::`samples` for any color attachments
- R = popcount(associated coverage bits) / (N / M)

If `coverageModulationTableEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the value R is computed using a programmable lookup table. The lookup table has N / M elements, and the element of the table is selected by:

- R = `pCoverageModulationTable`\[popcount(associated coverage bits)-1]

Note that the table does not have an entry for popcount(associated coverage bits) = 0, because such samples would have been killed.

The values of `pCoverageModulationTable` **may** be rounded to an implementation-dependent precision, which is at least as fine as 1 / N, and clamped to \[0,1].

For each color attachment with a floating-point or normalized color format, each fragment output color value is replicated to M values which **can** each be modulated (multiplied) by that color sample’s associated value of R. Which components are modulated is controlled by `coverageModulationMode`.

If this structure is not included in the `pNext` chain, it is as if `coverageModulationMode` is [VK\_COVERAGE\_MODULATION\_MODE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html).

If the [coverage reduction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-coverage-reduction) is [VK\_COVERAGE\_REDUCTION\_MODE\_TRUNCATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html), each color sample is associated with only a single coverage sample. In this case, it is as if `coverageModulationMode` is [VK\_COVERAGE\_MODULATION\_MODE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html).

### Valid Usage

- If `coverageModulationTableEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `coverageModulationTableCount` **must** be equal to the number of rasterization samples divided by the number of color samples in the subpass

## See Also

[VK\_NV\_framebuffer\_mixed\_samples](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_framebuffer_mixed_samples.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCoverageModulationModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageModulationModeNV.html), [VkPipelineCoverageModulationStateCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageModulationStateCreateFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
