[**VkRasterizationOrderAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html) — Specify rasterization order for a graphics pipeline

Possible values of [VkPipelineRasterizationStateRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateRasterizationOrderAMD.html)::`rasterizationOrder`, specifying the primitive rasterization order, are:

```c
// Provided by VK_AMD_rasterization_order
typedef enum VkRasterizationOrderAMD {
    VK_RASTERIZATION_ORDER_STRICT_AMD = 0,
    VK_RASTERIZATION_ORDER_RELAXED_AMD = 1,
} VkRasterizationOrderAMD;
```

## Description

- [VK\_RASTERIZATION\_ORDER\_STRICT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html) specifies that operations for each primitive in a subpass **must** occur in [primitive order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-primitive-order).
- [VK\_RASTERIZATION\_ORDER\_RELAXED\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html) specifies that operations for each primitive in a subpass **may** not occur in [primitive order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-primitive-order).

## See Also

[VK\_AMD\_rasterization\_order](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_rasterization_order.html), [VkPipelineRasterizationStateRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateRasterizationOrderAMD.html)
