[**VkStencilOp**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) — Stencil comparison function

Possible values of the `failOp`, `passOp`, and `depthFailOp` members of [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html), specifying what happens to the stored stencil value if this or certain subsequent tests fail or pass, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkStencilOp {
    VK_STENCIL_OP_KEEP = 0,
    VK_STENCIL_OP_ZERO = 1,
    VK_STENCIL_OP_REPLACE = 2,
    VK_STENCIL_OP_INCREMENT_AND_CLAMP = 3,
    VK_STENCIL_OP_DECREMENT_AND_CLAMP = 4,
    VK_STENCIL_OP_INVERT = 5,
    VK_STENCIL_OP_INCREMENT_AND_WRAP = 6,
    VK_STENCIL_OP_DECREMENT_AND_WRAP = 7,
} VkStencilOp;
```

## Description

- [VK\_STENCIL\_OP\_KEEP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) keeps the current value.
- [VK\_STENCIL\_OP\_ZERO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) sets the value to 0.
- [VK\_STENCIL\_OP\_REPLACE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) sets the value to `reference`.
- [VK\_STENCIL\_OP\_INCREMENT\_AND\_CLAMP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) increments the current value and clamps to the maximum representable unsigned value.
- [VK\_STENCIL\_OP\_DECREMENT\_AND\_CLAMP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) decrements the current value and clamps to 0.
- [VK\_STENCIL\_OP\_INVERT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) bitwise-inverts the current value.
- [VK\_STENCIL\_OP\_INCREMENT\_AND\_WRAP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) increments the current value and wraps to 0 when the maximum value would have been exceeded.
- [VK\_STENCIL\_OP\_DECREMENT\_AND\_WRAP](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) decrements the current value and wraps to the maximum possible value when the value would go below 0.

For purposes of increment and decrement, the stencil bits are considered as an unsigned integer.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html), [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html), [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html)
