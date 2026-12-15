[**VkPipelineViewportDepthClampControlCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportDepthClampControlCreateInfoEXT.html) — Structure specifying parameters of a newly created pipeline depth clamp control state

The `VkPipelineViewportDepthClampControlCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_clamp_control
typedef struct VkPipelineViewportDepthClampControlCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDepthClampModeEXT depthClampMode;
    const VkDepthClampRangeEXT* pDepthClampRange;
} VkPipelineViewportDepthClampControlCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `depthClampMode` determines how the clamp range is determined for each viewport.
- `pDepthClampRange` sets the depth clamp range for all viewports if `depthClampMode` is [VK\_DEPTH\_CLAMP\_MODE\_USER\_DEFINED\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html).

## Description

This structure extends `VkPipelineViewportStateCreateInfo` and specifies the depth clamp range used in the pipeline. If this structure is not provided in the `pNext` chain then `depthClampMode` defaults to [VK\_DEPTH\_CLAMP\_MODE\_VIEWPORT\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html).

### Valid Usage

- If `depthClampMode` is [VK\_DEPTH\_CLAMP\_MODE\_USER\_DEFINED\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html), and the pipeline is not created with [VK\_DYNAMIC\_STATE\_DEPTH\_CLAMP\_RANGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), then `pDepthClampRange` **must** be a valid pointer to a valid `VkDepthClampRangeEXT` structure

## See Also

[VK\_EXT\_depth\_clamp\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_clamp_control.html), [VkDepthClampModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampModeEXT.html), [VkDepthClampRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthClampRangeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
