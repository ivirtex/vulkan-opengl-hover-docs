[**VkPipelineRasterizationStateRasterizationOrderAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateRasterizationOrderAMD.html) — Structure defining rasterization order for a graphics pipeline

The rasterization order to use for a graphics pipeline is specified by adding a `VkPipelineRasterizationStateRasterizationOrderAMD` structure to the `pNext` chain of a [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html) structure.

The `VkPipelineRasterizationStateRasterizationOrderAMD` structure is defined as:

```c
// Provided by VK_AMD_rasterization_order
typedef struct VkPipelineRasterizationStateRasterizationOrderAMD {
    VkStructureType sType;
    const void* pNext;
    VkRasterizationOrderAMD rasterizationOrder;
} VkPipelineRasterizationStateRasterizationOrderAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rasterizationOrder` is a [VkRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html) value specifying the primitive rasterization order to use.

## Description

If the `VK_AMD_rasterization_order` device extension is not enabled or the application does not request a particular rasterization order through specifying a `VkPipelineRasterizationStateRasterizationOrderAMD` structure then the rasterization order used by the graphics pipeline defaults to [VK\_RASTERIZATION\_ORDER\_STRICT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html).

## See Also

[VK\_AMD\_rasterization\_order](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_rasterization_order.html), [VkRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
