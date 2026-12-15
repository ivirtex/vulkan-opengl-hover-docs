[**VkGraphicsPipelineCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) — Structure specifying parameters of a newly created graphics pipeline

The `VkGraphicsPipelineCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkGraphicsPipelineCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineCreateFlags flags;
    uint32_t stageCount;
    const VkPipelineShaderStageCreateInfo* pStages;
    const VkPipelineVertexInputStateCreateInfo* pVertexInputState;
    const VkPipelineInputAssemblyStateCreateInfo* pInputAssemblyState;
    const VkPipelineTessellationStateCreateInfo* pTessellationState;
    const VkPipelineViewportStateCreateInfo* pViewportState;
    const VkPipelineRasterizationStateCreateInfo* pRasterizationState;
    const VkPipelineMultisampleStateCreateInfo* pMultisampleState;
    const VkPipelineDepthStencilStateCreateInfo* pDepthStencilState;
    const VkPipelineColorBlendStateCreateInfo* pColorBlendState;
    const VkPipelineDynamicStateCreateInfo* pDynamicState;
    VkPipelineLayout layout;
    VkRenderPass renderPass;
    uint32_t subpass;
    VkPipeline basePipelineHandle;
    int32_t basePipelineIndex;
} VkGraphicsPipelineCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) specifying how the pipeline will be generated.
- `stageCount` is the number of entries in the `pStages` array.
- `pStages` is a pointer to an array of `stageCount` [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) structures describing the set of the shader stages to be included in the graphics pipeline.
- `pVertexInputState` is a pointer to a [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html) structure. It is ignored if the pipeline includes a mesh shader stage. It **can** be `NULL` if the pipeline is created with the [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state set.
- `pInputAssemblyState` is a pointer to a [VkPipelineInputAssemblyStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInputAssemblyStateCreateInfo.html) structure which determines input assembly behavior for vertex shading, as described in [Drawing Commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing). If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with both [VK\_DYNAMIC\_STATE\_PRIMITIVE\_RESTART\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_PRIMITIVE\_TOPOLOGY](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set and [`dynamicPrimitiveTopologyUnrestricted`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-dynamicPrimitiveTopologyUnrestricted) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). It is ignored if the pipeline includes a mesh shader stage.
- `pTessellationState` is a pointer to a [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html) structure defining tessellation state used by tessellation shaders. It **can** be `NULL` if the pipeline is created with the [VK\_DYNAMIC\_STATE\_PATCH\_CONTROL\_POINTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state set.
- `pViewportState` is a pointer to a [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html) structure defining viewport state used when rasterization is enabled. If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with both [VK\_DYNAMIC\_STATE\_VIEWPORT\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_SCISSOR\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set.
- `pRasterizationState` is a pointer to a [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html) structure defining rasterization state. If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with all of [VK\_DYNAMIC\_STATE\_DEPTH\_CLAMP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_POLYGON\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_CULL\_MODE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_FRONT\_FACE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DEPTH\_BIAS\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DEPTH\_BIAS](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_LINE\_WIDTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set.
- `pMultisampleState` is a pointer to a [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html) structure defining multisample state used when rasterization is enabled. If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with all of [VK\_DYNAMIC\_STATE\_RASTERIZATION\_SAMPLES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_SAMPLE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_COVERAGE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set, and either the [alphaToOne](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-alphaToOne) feature is not enabled or [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_ONE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) is set, in which case [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html)::`sampleShadingEnable` is assumed to be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).
- `pDepthStencilState` is a pointer to a [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html) structure defining depth/stencil state used when rasterization is enabled for depth or stencil attachments accessed during rendering. If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with all of [VK\_DYNAMIC\_STATE\_DEPTH\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DEPTH\_WRITE\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DEPTH\_COMPARE\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_DEPTH\_BOUNDS\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_STENCIL\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_STENCIL\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_DEPTH\_BOUNDS](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set.
- `pColorBlendState` is a pointer to a [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html) structure defining color blend state used when rasterization is enabled for any color attachments accessed during rendering. If the `VK_EXT_extended_dynamic_state3` extension is enabled, it **can** be `NULL` if the pipeline is created with all of [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_EQUATION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_COLOR\_WRITE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), and [VK\_DYNAMIC\_STATE\_BLEND\_CONSTANTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states set.
- `pDynamicState` is a pointer to a [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html) structure defining which properties of the pipeline state object are dynamic and **can** be changed independently of the pipeline state. This **can** be `NULL`, which means no state in the pipeline is considered dynamic.
- `layout` is the description of binding locations used by both the pipeline and descriptor sets used with the pipeline. If [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`apiVersion` is greater than or equal to Vulkan 1.3 or [VK\_KHR\_maintenance4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance4.html) is enabled `layout` **must** not be accessed by the implementation outside of the duration of the command this structure is passed to.
- `renderPass` is a handle to a render pass object describing the environment in which the pipeline will be used. The pipeline **must** only be used with a render pass instance compatible with the one provided. See [Render Pass Compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-compatibility) for more information. The implementation **must** not access this object outside of the duration of the command this structure is passed to.
- `subpass` is the index of the subpass in the render pass where this pipeline will be used.
- `basePipelineHandle` is a pipeline to derive from.
- `basePipelineIndex` is an index into the `pCreateInfos` parameter to use as a pipeline to derive from.

## Description

The parameters `basePipelineHandle` and `basePipelineIndex` are described in more detail in [Pipeline Derivatives](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-pipeline-derivatives).

If any shader stage fails to compile, the compile log will be reported back to the application, and [VK\_ERROR\_INVALID\_SHADER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be generated.

> With `VK_EXT_extended_dynamic_state3`, it is possible that many of the `VkGraphicsPipelineCreateInfo` members above **can** be `NULL` because all their state is dynamic and therefore ignored. This is optional so the application **can** still use a valid pointer if it needs to set the `pNext` or `flags` fields to specify state for other extensions.

The state required for a graphics pipeline is divided into [vertex input state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-vertex-input), [pre-rasterization shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization), [fragment shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-fragment-shader), and [fragment output state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-fragment-output).

### Vertex Input State

Vertex input state is defined by:

- [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html)
- [VkPipelineInputAssemblyStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInputAssemblyStateCreateInfo.html)

If this pipeline specifies [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) either directly or by including it as a pipeline library and its `pStages` includes a vertex shader, this state **must** be specified to create a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete).

If a pipeline includes [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_VERTEX\_INPUT\_INTERFACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) in [VkGraphicsPipelineLibraryCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html)::`flags` either explicitly or as a default, and either the conditions requiring this state for a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete) are met or this pipeline does not specify [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) in any way, that pipeline **must** specify this state directly.

### Pre-Rasterization Shader State

Pre-rasterization shader state is defined by:

- [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) entries for:

  - Vertex shaders
  - Tessellation control shaders
  - Tessellation evaluation shaders
  - Geometry shaders
  - Task shaders
  - Mesh shaders
- Within the [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), all descriptor sets with pre-rasterization shader bindings if [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) was specified.

  - If [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) was not specified, the full pipeline layout **must** be specified.
- [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html)
- [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)
- [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html)
- [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html) and `subpass` parameter
- The `viewMask` parameter of [VkPipelineRenderingCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRenderingCreateInfo.html) (formats are ignored)
- [VkPipelineDiscardRectangleStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDiscardRectangleStateCreateInfoEXT.html)
- [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html)
- Inclusion/omission of the [VK\_PIPELINE\_CREATE\_2\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) flag

This state **must** be specified to create a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete).

If either the `pNext` chain includes a [VkGraphicsPipelineLibraryCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html) structure with [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_PRE\_RASTERIZATION\_SHADERS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) included in `flags`, or it is not specified and would default to include that value, this state **must** be specified in the pipeline.

### Fragment Shader State

Fragment shader state is defined by:

- A [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) entry for the fragment shader
- Within the [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), all descriptor sets with fragment shader bindings if [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) was specified.

  - If [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html) was not specified, the full pipeline layout **must** be specified.
- [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html) if [sample shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading) is enabled or `renderpass` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html)
- [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html) and `subpass` parameter
- The `viewMask` parameter of [VkPipelineRenderingCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRenderingCreateInfo.html) (formats are ignored)
- [VkPipelineFragmentShadingRateStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateStateCreateInfoKHR.html)
- [VkPipelineFragmentShadingRateEnumStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineFragmentShadingRateEnumStateCreateInfoNV.html)
- [VkPipelineRepresentativeFragmentTestStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRepresentativeFragmentTestStateCreateInfoNV.html)
- Inclusion/omission of the [VK\_PIPELINE\_RASTERIZATION\_STATE\_CREATE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) flag
- Inclusion/omission of the [VK\_PIPELINE\_RASTERIZATION\_STATE\_CREATE\_FRAGMENT\_DENSITY\_MAP\_ATTACHMENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) flag
- [VkRenderingInputAttachmentIndexInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInputAttachmentIndexInfo.html)
- Inclusion/omission of the [VK\_PIPELINE\_CREATE\_2\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) flag
- The `customResolve` parameter of [VkCustomResolveCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCustomResolveCreateInfoEXT.html). Formats are ignored, and not including the structure behaves identically to setting `customResolve` to [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), unlike in [fragment output interface state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-fragment-output).

If a pipeline specifies [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) either directly or by including it as a pipeline library and `rasterizerDiscardEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) or [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) is used, this state **must** be specified to create a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete).

If a pipeline includes [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_FRAGMENT\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) in [VkGraphicsPipelineLibraryCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html)::`flags` either explicitly or as a default, and either the conditions requiring this state for a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete) are met or this pipeline does not specify [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) in any way, that pipeline **must** specify this state directly.

### Fragment Output State

Fragment output state is defined by:

- [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html)
- [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html) and `subpass` parameter
- [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html)
- The format parameters of [VkPipelineRenderingCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRenderingCreateInfo.html) (`viewMask` is ignored)
- [VkAttachmentSampleCountInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentSampleCountInfoAMD.html)
- [VkAttachmentSampleCountInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentSampleCountInfoNV.html)
- [VkExternalFormatANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatANDROID.html)
- [VkCustomResolveCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCustomResolveCreateInfoEXT.html)
- Inclusion/omission of the [VK\_PIPELINE\_CREATE\_COLOR\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) and [VK\_PIPELINE\_CREATE\_DEPTH\_STENCIL\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) flags
- Inclusion/omission of the [VK\_PIPELINE\_CREATE\_2\_ENABLE\_LEGACY\_DITHERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) flag
- [VkRenderingAttachmentLocationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentLocationInfo.html)

If a pipeline specifies [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) either directly or by including it as a pipeline library and `rasterizerDiscardEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) or [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) is used, this state **must** be specified to create a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete).

If a pipeline includes [VK\_GRAPHICS\_PIPELINE\_LIBRARY\_FRAGMENT\_OUTPUT\_INTERFACE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryFlagBitsEXT.html) in [VkGraphicsPipelineLibraryCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineLibraryCreateInfoEXT.html)::`flags` either explicitly or as a default, and either the conditions requiring this state for a [complete graphics pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-complete) are met or this pipeline does not specify [pre-rasterization state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) in any way, that pipeline **must** specify this state directly.

### Dynamic State

Dynamic state values set via `pDynamicState` **must** be ignored if the state they correspond to is not otherwise statically set by one of the state subsets used to create the pipeline. Additionally, setting dynamic state values **must** not modify whether state in a linked library is static or dynamic; this is set and unchangeable when the library is created. For example, if a pipeline only included [pre-rasterization shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization), then any dynamic state value corresponding to depth or stencil testing has no effect. Any linked library that has dynamic state enabled that same dynamic state **must** also be enabled in all the other linked libraries to which that dynamic state applies.

#### Complete Graphics Pipelines

A complete graphics pipeline always includes [pre-rasterization shader state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization), with other subsets included depending on that state as specified in the above sections.

#### Graphics Pipeline Library Layouts

If different subsets are linked together with pipeline layouts created with [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html), the final effective pipeline layout is effectively the union of the linked pipeline layouts. When binding descriptor sets for this pipeline, the pipeline layout used **must** be compatible with this union. This pipeline layout **can** be overridden when linking with [VK\_PIPELINE\_CREATE\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) by providing a [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) that is [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-compatibility) with this union other than [VK\_PIPELINE\_LAYOUT\_CREATE\_INDEPENDENT\_SETS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateFlagBits.html), or when linking without [VK\_PIPELINE\_CREATE\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) by providing a [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) that is fully [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-compatibility) with this union.

If the `pNext` chain includes a [VkPipelineCreateFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2CreateInfo.html) structure, [VkPipelineCreateFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2CreateInfo.html)::`flags` from that structure is used instead of `flags` from this structure.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html#_description)
