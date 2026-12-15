[**VkCompareOp**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) — Comparison operator for depth, stencil, and sampler operations

*Comparison operators* compare a *reference* and a *test* value, and return a true (“passed”) or false (“failed”) value depending on the comparison operator chosen. The supported operators are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkCompareOp {
    VK_COMPARE_OP_NEVER = 0,
    VK_COMPARE_OP_LESS = 1,
    VK_COMPARE_OP_EQUAL = 2,
    VK_COMPARE_OP_LESS_OR_EQUAL = 3,
    VK_COMPARE_OP_GREATER = 4,
    VK_COMPARE_OP_NOT_EQUAL = 5,
    VK_COMPARE_OP_GREATER_OR_EQUAL = 6,
    VK_COMPARE_OP_ALWAYS = 7,
} VkCompareOp;
```

## Description

- [VK\_COMPARE\_OP\_NEVER](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison always evaluates false.
- [VK\_COMPARE\_OP\_LESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* &lt; *test*.
- [VK\_COMPARE\_OP\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* = *test*.
- [VK\_COMPARE\_OP\_LESS\_OR\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* ≤ *test*.
- [VK\_COMPARE\_OP\_GREATER](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* &gt; *test*.
- [VK\_COMPARE\_OP\_NOT\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* ≠ *test*.
- [VK\_COMPARE\_OP\_GREATER\_OR\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison evaluates *reference* ≥ *test*.
- [VK\_COMPARE\_OP\_ALWAYS](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) specifies that the comparison always evaluates true.

Comparison operators are used for:

- The [Depth Compare Operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-depth-compare-operation) operator for a sampler, specified by [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`compareOp`.
- The stencil comparison operator for the [stencil test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-stencil), specified by [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html)::`compareOp` or [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html)::`compareOp`.
- The [Depth Comparison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth-comparison) operator for the [depth test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth), specified by [vkCmdSetDepthCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthCompareOp.html)::`depthCompareOp` or [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html)::`depthCompareOp`.

Each such use describes how the *reference* and *test* values for that comparison are determined.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html), [vkCmdSetDepthCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthCompareOp.html), [vkCmdSetDepthCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthCompareOp.html), [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html), [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html)
