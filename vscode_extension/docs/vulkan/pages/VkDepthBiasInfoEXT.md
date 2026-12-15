[**VkDepthBiasInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasInfoEXT.html) — Structure specifying depth bias parameters

The `VkDepthBiasInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_depth_bias_control
typedef struct VkDepthBiasInfoEXT {
    VkStructureType sType;
    const void* pNext;
    float depthBiasConstantFactor;
    float depthBiasClamp;
    float depthBiasSlopeFactor;
} VkDepthBiasInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `depthBiasConstantFactor` is a scalar factor controlling the constant depth value added to each fragment.
- `depthBiasClamp` is the maximum (or minimum) depth bias of a fragment.
- `depthBiasSlopeFactor` is a scalar factor applied to a fragment’s slope in depth bias calculations.

## Description

If `pNext` does not contain a [VkDepthBiasRepresentationInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationInfoEXT.html) structure, then this command is equivalent to including a [VkDepthBiasRepresentationInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationInfoEXT.html) with `depthBiasExact` set to [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) and `depthBiasRepresentation` set to [VK\_DEPTH\_BIAS\_REPRESENTATION\_LEAST\_REPRESENTABLE\_VALUE\_FORMAT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDepthBiasRepresentationEXT.html).

### Valid Usage

- If the [`depthBiasClamp`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthBiasClamp) feature is not enabled, `depthBiasClamp` **must** be `0.0`

## See Also

[VK\_EXT\_depth\_bias\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_bias_control.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetDepthBias2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBias2EXT.html)
