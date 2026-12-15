[**VkStencilOpState**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html) — Structure specifying stencil operation state

The `VkStencilOpState` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkStencilOpState {
    VkStencilOp failOp;
    VkStencilOp passOp;
    VkStencilOp depthFailOp;
    VkCompareOp compareOp;
    uint32_t compareMask;
    uint32_t writeMask;
    uint32_t reference;
} VkStencilOpState;
```

## Members

- `failOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that fail the stencil test.
- `passOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that pass both the depth and stencil tests.
- `depthFailOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that pass the stencil test and fail the depth test.
- `compareOp` is a [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) value specifying the comparison operator used in the stencil test.
- `compareMask` selects the bits of the unsigned integer stencil values participating in the stencil test.
- `writeMask` selects the bits of the unsigned integer stencil values updated by the stencil test in the stencil framebuffer attachment.
- `reference` is an integer stencil reference value that is used in the unsigned stencil comparison.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html), [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html)
