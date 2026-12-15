[**VkPipelineInputAssemblyStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInputAssemblyStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline input assembly state

Drawing can be achieved in two modes:

- [Programmable Mesh Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-mesh-shading), the mesh shader assembles primitives, or
- [Programmable Primitive Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-primitive-shading), the input primitives are assembled as follows.

Each draw is made up of zero or more vertices and zero or more instances, which are processed by the device and result in the assembly of primitives. Primitives are assembled according to the `pInputAssemblyState` member of the [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) structure, which is of type `VkPipelineInputAssemblyStateCreateInfo`:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineInputAssemblyStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineInputAssemblyStateCreateFlags flags;
    VkPrimitiveTopology topology;
    VkBool32 primitiveRestartEnable;
} VkPipelineInputAssemblyStateCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `topology` is a [VkPrimitiveTopology](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html) defining the primitive topology, as described below.
- `primitiveRestartEnable` controls whether a special vertex index value is treated as restarting the assembly of primitives. This enable only applies to indexed draws ([vkCmdDrawIndexed](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexed.html), [vkCmdDrawMultiIndexedEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMultiIndexedEXT.html), and [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html)), and the special index value is either 0xFFFFFFFF when the `indexType` parameter of Vulkan 1.4 or `vkCmdBindIndexBuffer2` or `vkCmdBindIndexBuffer` is equal to [VK\_INDEX\_TYPE\_UINT32](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html); 0xFF when `indexType` is equal to [VK\_INDEX\_TYPE\_UINT8](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html); or 0xFFFF when `indexType` is equal to [VK\_INDEX\_TYPE\_UINT16](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html). Primitive restart is not allowed for “list” topologies, unless one of the features [`primitiveTopologyPatchListRestart`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveTopologyPatchListRestart) (for [VK\_PRIMITIVE\_TOPOLOGY\_PATCH\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html)) or [`primitiveTopologyListRestart`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveTopologyListRestart) (for all other list topologies) is enabled. If the [`primitiveRestartIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveRestartIndex) feature is enabled, [vkCmdSetPrimitiveRestartIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveRestartIndexEXT.html) **can** be used to set a custom index for primitive restart.

## Description

Restarting the assembly of primitives discards the most recent index values if those elements formed an incomplete primitive, and restarts the primitive assembly using the subsequent indices, but only assembling the immediately following element through the end of the originally specified elements. The primitive restart index value comparison is performed before adding the `vertexOffset` value to the index value.

### Valid Usage

- If the [`primitiveTopologyListRestart`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveTopologyListRestart) feature is not enabled, and `topology` is [VK\_PRIMITIVE\_TOPOLOGY\_POINT\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), or [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), `primitiveRestartEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`primitiveTopologyPatchListRestart`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-primitiveTopologyPatchListRestart) feature is not enabled, and `topology` is [VK\_PRIMITIVE\_TOPOLOGY\_PATCH\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), `primitiveRestartEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`geometryShader`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-geometryShader) feature is not enabled, `topology` **must** not be any of [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_STRIP\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html) or [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_STRIP\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html)
- If the [`tessellationShader`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tessellationShader) feature is not enabled, `topology` **must** not be [VK\_PRIMITIVE\_TOPOLOGY\_PATCH\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkPipelineInputAssemblyStateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineInputAssemblyStateCreateFlags.html), [VkPrimitiveTopology](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
