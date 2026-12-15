[**VkDrawIndexedIndirectCommand**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndexedIndirectCommand.html) — Structure specifying an indexed indirect drawing command

The `VkDrawIndexedIndirectCommand` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDrawIndexedIndirectCommand {
    uint32_t indexCount;
    uint32_t instanceCount;
    uint32_t firstIndex;
    int32_t vertexOffset;
    uint32_t firstInstance;
} VkDrawIndexedIndirectCommand;
```

## Members

- `indexCount` is the number of vertices to draw.
- `instanceCount` is the number of instances to draw.
- `firstIndex` is the base index within the index buffer.
- `vertexOffset` is the value added to the vertex index before indexing into the vertex buffer.
- `firstInstance` is the instance ID of the first instance to draw.

## Description

The members of `VkDrawIndexedIndirectCommand` have the same meaning as the similarly named parameters of [vkCmdDrawIndexed](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexed.html).

### Valid Usage

- If the bound graphics pipeline state was created with [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html) in the `pNext` chain of [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`pVertexInputState`, any member of [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html)::`pVertexBindingDivisors` has a value other than `1` in `divisor`, and [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`supportsNonZeroFirstInstance` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then `firstInstance` **must** be `0`
- If [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects) are used for drawing or the bound graphics pipeline state was created with the [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state enabled, any member of the `pVertexBindingDescriptions` parameter to the [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html) call that sets this dynamic state has a value other than `1` in `divisor`, and [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`supportsNonZeroFirstInstance` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then `firstInstance` **must** be `0`

<!--THE END-->

- If [robust buffer access 2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access2) is not enabled for all currently bound pre-rasterization shaders, (`indexSize` × (`firstIndex` + `indexCount`)) **must** be less than or equal to the size of the [bound index buffer range](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#index-buffer-range), with `indexSize` being based on the type specified by `indexType`, and the other parameters sourced from this command
- If the [`drawIndirectFirstInstance`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-drawIndirectFirstInstance) feature is not enabled, `firstInstance` **must** be `0`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html)
