[**VkIndirectCommandsTokenTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) — Enum specifying token commands

Possible values of those elements of the [VkIndirectCommandsLayoutCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoNV.html)::`pTokens` array specifying command tokens (other elements of the array specify command parameters) are:

```c
// Provided by VK_NV_device_generated_commands
typedef enum VkIndirectCommandsTokenTypeNV {
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_SHADER_GROUP_NV = 0,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_STATE_FLAGS_NV = 1,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_INDEX_BUFFER_NV = 2,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_VERTEX_BUFFER_NV = 3,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PUSH_CONSTANT_NV = 4,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_INDEXED_NV = 5,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_NV = 6,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_TASKS_NV = 7,
  // Provided by VK_EXT_descriptor_heap with VK_NV_device_generated_commands
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PUSH_DATA_NV = 1000135000,
  // Provided by VK_EXT_mesh_shader with VK_NV_device_generated_commands
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_MESH_TASKS_NV = 1000328000,
  // Provided by VK_NV_device_generated_commands_compute
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PIPELINE_NV = 1000428003,
  // Provided by VK_NV_device_generated_commands_compute
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DISPATCH_NV = 1000428004,
} VkIndirectCommandsTokenTypeNV;
```

## Description

| Token type | Equivalent command |
|---|---|
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SHADER\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdBindPipelineShaderGroupNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipelineShaderGroupNV.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_STATE\_FLAGS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | \- |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_VERTEX\_BUFFER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdBindVertexBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_CONSTANT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdPushConstants](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_INDEXED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdDrawIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_TASKS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdDrawMeshTasksIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectNV.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdDrawMeshTasksIndirectEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectEXT.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PIPELINE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdBindPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipeline.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DISPATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) | [vkCmdDispatchIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html) |

Table 1. Supported Indirect Command Tokens

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkIndirectCommandsLayoutTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html)
