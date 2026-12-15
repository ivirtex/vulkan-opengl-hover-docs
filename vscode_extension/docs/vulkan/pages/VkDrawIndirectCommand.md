[**VkDrawIndirectCommand**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCommand.html) — Structure specifying an indirect drawing command

The `VkDrawIndirectCommand` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDrawIndirectCommand {
    uint32_t vertexCount;
    uint32_t instanceCount;
    uint32_t firstVertex;
    uint32_t firstInstance;
} VkDrawIndirectCommand;
```

## Members

- `vertexCount` is the number of vertices to draw.
- `instanceCount` is the number of instances to draw.
- `firstVertex` is the index of the first vertex to draw.
- `firstInstance` is the instance ID of the first instance to draw.

## Description

The members of `VkDrawIndirectCommand` have the same meaning as the similarly named parameters of [vkCmdDraw](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDraw.html).

### Valid Usage

- If the bound graphics pipeline state was created with [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html) in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`pVertexInputState`, any member of [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html)::`pVertexBindingDivisors` has a value other than `1` in `divisor`, and [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`supportsNonZeroFirstInstance` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then `firstInstance` **must** be `0`
- If [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects) are used for drawing or the bound graphics pipeline state was created with the [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state enabled, any member of the `pVertexBindingDescriptions` parameter to the [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html) call that sets this dynamic state has a value other than `1` in `divisor`, and [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`supportsNonZeroFirstInstance` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then `firstInstance` **must** be `0`

<!--THE END-->

- If the [`drawIndirectFirstInstance`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-drawIndirectFirstInstance) feature is not enabled, `firstInstance` **must** be `0`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [vkCmdDrawIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect.html)
