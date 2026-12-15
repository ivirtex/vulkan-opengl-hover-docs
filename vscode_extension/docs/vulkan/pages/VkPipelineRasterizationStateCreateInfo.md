[**VkPipelineRasterizationStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline rasterization state

The `VkPipelineRasterizationStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineRasterizationStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineRasterizationStateCreateFlags flags;
    VkBool32 depthClampEnable;
    VkBool32 rasterizerDiscardEnable;
    VkPolygonMode polygonMode;
    VkCullModeFlags cullMode;
    VkFrontFace frontFace;
    VkBool32 depthBiasEnable;
    float depthBiasConstantFactor;
    float depthBiasClamp;
    float depthBiasSlopeFactor;
    float lineWidth;
} VkPipelineRasterizationStateCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `depthClampEnable` controls whether to clamp the fragment’s depth values as described in [Depth Test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth). If the pipeline is not created with [VkPipelineRasterizationDepthClipStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationDepthClipStateCreateInfoEXT.html) present then enabling depth clamp will also disable clipping primitives to the z planes of the frustum as described in [Primitive Clipping](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-clipping). Otherwise depth clipping is controlled by the state set in [VkPipelineRasterizationDepthClipStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationDepthClipStateCreateInfoEXT.html).
- `rasterizerDiscardEnable` controls whether primitives are discarded immediately before the rasterization stage.
- `polygonMode` is the triangle rendering mode. See [VkPolygonMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html).
- `cullMode` is the triangle facing direction used for primitive culling. See [VkCullModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlagBits.html).
- `frontFace` is a [VkFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html) value specifying the front-facing triangle orientation to be used for culling.
- `depthBiasEnable` controls whether to bias fragment depth values.
- `depthBiasConstantFactor` is a scalar factor controlling the constant depth value added to each fragment.
- `depthBiasClamp` is the maximum (or minimum) depth bias of a fragment.
- `depthBiasSlopeFactor` is a scalar factor applied to a fragment’s slope in depth bias calculations.
- `lineWidth` is the width of rasterized line segments.

## Description

The application **can** also add a `VkPipelineRasterizationStateRasterizationOrderAMD` structure to the `pNext` chain of a [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html) structure. This structure enables selecting the rasterization order to use when rendering with the corresponding graphics pipeline as described in [Rasterization Order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-order).

### Valid Usage

- If the [`depthClamp`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthClamp) feature is not enabled, `depthClampEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`fillModeNonSolid`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fillModeNonSolid) feature is not enabled, `polygonMode` **must** be [VK\_POLYGON\_MODE\_FILL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) or [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)
- If the `VK_NV_fill_rectangle` extension is not enabled, `polygonMode` **must** not be [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCullModeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCullModeFlags.html), [VkFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrontFace.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkPipelineRasterizationStateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateFlags.html), [VkPolygonMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
