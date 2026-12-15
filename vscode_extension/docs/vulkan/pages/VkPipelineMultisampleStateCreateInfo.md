[**VkPipelineMultisampleStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline multisample state

The `VkPipelineMultisampleStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineMultisampleStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineMultisampleStateCreateFlags flags;
    VkSampleCountFlagBits rasterizationSamples;
    VkBool32 sampleShadingEnable;
    float minSampleShading;
    const VkSampleMask* pSampleMask;
    VkBool32 alphaToCoverageEnable;
    VkBool32 alphaToOneEnable;
} VkPipelineMultisampleStateCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `rasterizationSamples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value specifying the number of samples used in rasterization. This value is ignored for the purposes of setting the number of samples used in rasterization if the pipeline is created with the [VK\_DYNAMIC\_STATE\_RASTERIZATION\_SAMPLES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state set, but if [VK\_DYNAMIC\_STATE\_SAMPLE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state is not set, it is still used to define the size of the `pSampleMask` array as described below.
- `sampleShadingEnable` **can** be used to enable [Sample Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading).
- `minSampleShading` specifies a minimum fraction of sample shading if `sampleShadingEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `pSampleMask` is a pointer to an array of [VkSampleMask](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleMask.html) values used in the [sample mask test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-samplemask).
- `alphaToCoverageEnable` controls whether a temporary coverage value is generated based on the alpha component of the fragment’s first color output as specified in the [Multisample Coverage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-covg) section.
- `alphaToOneEnable` controls whether the alpha component of the fragment’s first color output is replaced with one as described in [Multisample Coverage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-covg).

## Description

Each bit in the sample mask is associated with a unique [sample index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) as defined for the [coverage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask). Each bit b for mask word w in the sample mask corresponds to sample index i, where i = 32 × w + b. `pSampleMask` has a length equal to ⌈ `rasterizationSamples` / 32 ⌉ words.

If `pSampleMask` is `NULL`, it is treated as if the mask has all bits set to `1`.

### Valid Usage

- If the [`sampleRateShading`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sampleRateShading) feature is not enabled, `sampleShadingEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`alphaToOne`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-alphaToOne) feature is not enabled, `alphaToOneEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- `minSampleShading` **must** be in the range \[0,1]
- If the `VK_NV_framebuffer_mixed_samples` extension is enabled, and the [`coverageReductionMode`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-coverageReductionMode) feature is not enabled, or the `pNext` chain does not contain `VkPipelineCoverageReductionStateCreateInfoNV`, or `VkPipelineCoverageReductionStateCreateInfoNV`::`coverageReductionMode` is not set to [VK\_COVERAGE\_REDUCTION\_MODE\_TRUNCATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCoverageReductionModeNV.html), and the subpass has any color attachments, and `rasterizationSamples` is greater than the number of color samples, then [sample shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading) **must** not be enabled

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkPipelineMultisampleStateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateFlags.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkSampleMask](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleMask.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
