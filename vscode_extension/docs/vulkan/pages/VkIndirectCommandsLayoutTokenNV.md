[**VkIndirectCommandsLayoutTokenNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html) — Struct specifying the details of an indirect command layout token

The `VkIndirectCommandsLayoutTokenNV` structure specifies details to the function arguments that need to be known at layout creation time:

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkIndirectCommandsLayoutTokenNV {
    VkStructureType sType;
    const void* pNext;
    VkIndirectCommandsTokenTypeNV tokenType;
    uint32_t stream;
    uint32_t offset;
    uint32_t vertexBindingUnit;
    VkBool32 vertexDynamicStride;
    VkPipelineLayout pushconstantPipelineLayout;
    VkShaderStageFlags pushconstantShaderStageFlags;
    uint32_t pushconstantOffset;
    uint32_t pushconstantSize;
    VkIndirectStateFlagsNV indirectStateFlags;
    uint32_t indexTypeCount;
    const VkIndexType* pIndexTypes;
    const uint32_t* pIndexTypeValues;
} VkIndirectCommandsLayoutTokenNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tokenType` is a [VkIndirectCommandsTokenTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) specifying the token command type.
- `stream` is the index of the input stream containing the token argument data.
- `offset` is a relative starting offset within the input stream memory for the token argument data.
- `vertexBindingUnit` is used for the vertex buffer binding command.
- `vertexDynamicStride` sets if the vertex buffer stride is provided by the binding command rather than the current bound graphics pipeline state.
- `pushconstantPipelineLayout` is the `VkPipelineLayout` used for the push constant command.
- `pushconstantShaderStageFlags` are the shader stage flags used for the push constant command.
- `pushconstantOffset` is the offset used for the push constant command.
- `pushconstantSize` is the size used for the push constant command.
- `indirectStateFlags` is a [VkIndirectStateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagsNV.html) bitfield indicating the active states for the state flag command.
- `indexTypeCount` is the optional size of the `pIndexTypes` and `pIndexTypeValues` array pairings. If not zero, it allows to register a custom `uint32_t` value to be treated as specific [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html).
- `pIndexTypes` is the used [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) for the corresponding `uint32_t` value entry in `pIndexTypeValues`.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html#_description)

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html), [VkIndirectCommandsTokenTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html), [VkIndirectStateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectStateFlagsNV.html), [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
