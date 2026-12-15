[**VkLogicOp**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) — Framebuffer logical operations

Logical operations are controlled by the `logicOpEnable` and `logicOp` members of [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html). The `logicOpEnable` state can also be controlled by [vkCmdSetLogicOpEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLogicOpEnableEXT.html) if the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. The `logicOp` state can also be controlled by [vkCmdSetLogicOpEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLogicOpEXT.html) if the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. If `logicOpEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then a logical operation selected by `logicOp` is applied between each color attachment and the fragment’s corresponding output value, and blending of all attachments is treated as if it were disabled. Any attachments using color formats for which logical operations are not supported simply pass through the color values unmodified. The logical operation is applied independently for each of the red, green, blue, and alpha components. The `logicOp` is selected from the following operations:

```c
// Provided by VK_VERSION_1_0
typedef enum VkLogicOp {
    VK_LOGIC_OP_CLEAR = 0,
    VK_LOGIC_OP_AND = 1,
    VK_LOGIC_OP_AND_REVERSE = 2,
    VK_LOGIC_OP_COPY = 3,
    VK_LOGIC_OP_AND_INVERTED = 4,
    VK_LOGIC_OP_NO_OP = 5,
    VK_LOGIC_OP_XOR = 6,
    VK_LOGIC_OP_OR = 7,
    VK_LOGIC_OP_NOR = 8,
    VK_LOGIC_OP_EQUIVALENT = 9,
    VK_LOGIC_OP_INVERT = 10,
    VK_LOGIC_OP_OR_REVERSE = 11,
    VK_LOGIC_OP_COPY_INVERTED = 12,
    VK_LOGIC_OP_OR_INVERTED = 13,
    VK_LOGIC_OP_NAND = 14,
    VK_LOGIC_OP_SET = 15,
} VkLogicOp;
```

## Description

The logical operations supported by Vulkan are summarized in the following table in which

- ¬ is bitwise invert,
- ∧ is bitwise and,
- ∨ is bitwise or,
- ⊕ is bitwise exclusive or,
- s is the fragment’s Rs0, Gs0, Bs0 or As0 component value for the fragment output corresponding to the color attachment being updated, and
- d is the color attachment’s R, G, B or A component value:

| Mode | Operation |
|---|---|
| [VK\_LOGIC\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | 0 |
| [VK\_LOGIC\_OP\_AND](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s ∧ d |
| [VK\_LOGIC\_OP\_AND\_REVERSE](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s ∧ ¬ d |
| [VK\_LOGIC\_OP\_COPY](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s |
| [VK\_LOGIC\_OP\_AND\_INVERTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ s ∧ d |
| [VK\_LOGIC\_OP\_NO\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | d |
| [VK\_LOGIC\_OP\_XOR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s ⊕ d |
| [VK\_LOGIC\_OP\_OR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s ∨ d |
| [VK\_LOGIC\_OP\_NOR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ (s ∨ d) |
| [VK\_LOGIC\_OP\_EQUIVALENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ (s ⊕ d) |
| [VK\_LOGIC\_OP\_INVERT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ d |
| [VK\_LOGIC\_OP\_OR\_REVERSE](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | s ∨ ¬ d |
| [VK\_LOGIC\_OP\_COPY\_INVERTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ s |
| [VK\_LOGIC\_OP\_OR\_INVERTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ s ∨ d |
| [VK\_LOGIC\_OP\_NAND](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | ¬ (s ∧ d) |
| [VK\_LOGIC\_OP\_SET](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) | all 1s |

Table 1. Logical Operations

The result of the logical operation is then written to the color attachment as controlled by the component write mask, described in [Color Write Mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-color-write-mask).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html), [vkCmdSetLogicOpEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLogicOpEXT.html)
