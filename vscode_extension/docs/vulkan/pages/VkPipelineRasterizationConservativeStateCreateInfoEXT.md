[**VkPipelineRasterizationConservativeStateCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationConservativeStateCreateInfoEXT.html) — Structure specifying conservative raster state

If the `pNext` chain of [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html) includes a `VkPipelineRasterizationConservativeStateCreateInfoEXT` structure, then that structure includes parameters controlling conservative rasterization.

`VkPipelineRasterizationConservativeStateCreateInfoEXT` is defined as:

```c
// Provided by VK_EXT_conservative_rasterization
typedef struct VkPipelineRasterizationConservativeStateCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkPipelineRasterizationConservativeStateCreateFlagsEXT flags;
    VkConservativeRasterizationModeEXT conservativeRasterizationMode;
    float extraPrimitiveOverestimationSize;
} VkPipelineRasterizationConservativeStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `conservativeRasterizationMode` is the conservative rasterization mode to use.
- `extraPrimitiveOverestimationSize` is the extra size in pixels to increase the generating primitive during conservative rasterization at each of its edges in `X` and `Y` equally in screen space beyond the base overestimation specified in `VkPhysicalDeviceConservativeRasterizationPropertiesEXT`::`primitiveOverestimationSize`. If `conservativeRasterizationMode` is not [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_OVERESTIMATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html), this value is ignored.

## Description

If this structure is not included in the `pNext` chain, `conservativeRasterizationMode` is considered to be [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html), and conservative rasterization is disabled.

Polygon rasterization **can** be made conservative by setting `conservativeRasterizationMode` to [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_OVERESTIMATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) or [VK\_CONSERVATIVE\_RASTERIZATION\_MODE\_UNDERESTIMATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html) in `VkPipelineRasterizationConservativeStateCreateInfoEXT`.

> If [`conservativePointAndLineRasterization`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-conservativePointAndLineRasterization) is supported, conservative rasterization can be applied to line and point primitives, otherwise it must be disabled.

### Valid Usage

- `extraPrimitiveOverestimationSize` **must** be in the range of `0.0` to `VkPhysicalDeviceConservativeRasterizationPropertiesEXT`::`maxExtraPrimitiveOverestimationSize` inclusive

## See Also

[VK\_EXT\_conservative\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conservative_rasterization.html), [VkConservativeRasterizationModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConservativeRasterizationModeEXT.html), [VkPipelineRasterizationConservativeStateCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationConservativeStateCreateFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
