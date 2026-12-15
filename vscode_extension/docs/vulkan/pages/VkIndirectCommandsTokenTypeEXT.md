[**VkIndirectCommandsTokenTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) — Enum specifying token commands

Possible values of those elements of the [VkIndirectCommandsLayoutCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutCreateInfoEXT.html)::`pTokens` array specifying command tokens (other elements of the array specify command parameters) are:

```c
// Provided by VK_EXT_device_generated_commands
typedef enum VkIndirectCommandsTokenTypeEXT {
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_EXECUTION_SET_EXT = 0,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PUSH_CONSTANT_EXT = 1,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_SEQUENCE_INDEX_EXT = 2,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_INDEX_BUFFER_EXT = 3,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_VERTEX_BUFFER_EXT = 4,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_INDEXED_EXT = 5,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_EXT = 6,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_INDEXED_COUNT_EXT = 7,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_COUNT_EXT = 8,
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DISPATCH_EXT = 9,
  // Provided by VK_EXT_descriptor_heap with VK_EXT_device_generated_commands
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PUSH_DATA_EXT = 1000135000,
  // Provided by VK_EXT_descriptor_heap with VK_EXT_device_generated_commands
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_PUSH_DATA_SEQUENCE_INDEX_EXT = 1000135001,
  // Provided by VK_EXT_device_generated_commands with VK_NV_mesh_shader
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_MESH_TASKS_NV_EXT = 1000202002,
  // Provided by VK_EXT_device_generated_commands with VK_NV_mesh_shader
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_MESH_TASKS_COUNT_NV_EXT = 1000202003,
  // Provided by VK_EXT_device_generated_commands with VK_EXT_mesh_shader
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_MESH_TASKS_EXT = 1000328000,
  // Provided by VK_EXT_device_generated_commands with VK_EXT_mesh_shader
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_DRAW_MESH_TASKS_COUNT_EXT = 1000328001,
  // Provided by VK_KHR_ray_tracing_maintenance1 with VK_EXT_device_generated_commands
    VK_INDIRECT_COMMANDS_TOKEN_TYPE_TRACE_RAYS2_EXT = 1000386004,
} VkIndirectCommandsTokenTypeEXT;
```

## Description

| **Common Tokens** | **Command Data** |
|---|---|
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | `u32[]` array of indices into the indirect execution set |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_CONSTANT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | `u32[]` raw data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | `u8[]` raw data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | `u32` placeholder data (not accessed by shader) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | `u32` placeholder data (not accessed by shader) |
| **Compute Tokens** | |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DISPATCH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDispatchIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirectCommand.html) |
| **Ray Tracing Tokens** | |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_TRACE\_RAYS2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkTraceRaysIndirectCommand2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTraceRaysIndirectCommand2KHR.html) |
| **Graphics State Tokens** | |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkBindIndexBufferIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBufferIndirectCommandEXT.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_VERTEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkBindVertexBufferIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindVertexBufferIndirectCommandEXT.html) |
| **Graphics Draw Tokens** | |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_INDEXED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndexedIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndexedIndirectCommand.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCommand.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawMeshTasksIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandEXT.html) |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawMeshTasksIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawMeshTasksIndirectCommandNV.html) |
| **Graphics Draw Count Tokens** | |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_INDEXED\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndirectCountIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCountIndirectCommandEXT.html) with VkDrawIndexedIndirectCommand |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndirectCountIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCountIndirectCommandEXT.html) with VkDrawIndirectCommand |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndirectCountIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCountIndirectCommandEXT.html) with VkDrawMeshTasksIndirectCommandEXT |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DRAW\_MESH\_TASKS\_COUNT\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | [VkDrawIndirectCountIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCountIndirectCommandEXT.html) with VkDrawMeshTasksIndirectCommandNV |

Table 1. Supported Indirect Command Tokens

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsLayoutTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenEXT.html)
