[**vkCmdExecuteGeneratedCommandsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsEXT.html) — Generate and execute commands on the device

With `VK_EXT_device_generated_commands`, the actual generation of commands as well as their execution on the device is handled as a single action with:

```c
// Provided by VK_EXT_device_generated_commands
void vkCmdExecuteGeneratedCommandsEXT(
    VkCommandBuffer commandBuffer,
    VkBool32 isPreprocessed,
    const VkGeneratedCommandsInfoEXT* pGeneratedCommandsInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `isPreprocessed` represents whether the input data has already been preprocessed on the device. If it is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) this command will implicitly trigger the preprocessing step, otherwise not.
- `pGeneratedCommandsInfo` is a pointer to a [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html) structure containing parameters affecting the generation of commands.

## Description

If the [VK\_INDIRECT\_COMMANDS\_LAYOUT\_USAGE\_UNORDERED\_SEQUENCES\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutUsageFlagBitsEXT.html) flag was used to create the [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html)::`indirectCommandsLayout` then the execution of sequences through this command **may** use implementation-defined ordering which is not guaranteed to be coherent using the same input data. It does not affect the order of token processing within a sequence. This is the implied ordering with [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DISPATCH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html).

After a call to `vkCmdExecuteGeneratedCommandsEXT`, command buffer state will become undefined according to the tokens executed. This table specifies the relationship between tokens used and state invalidation.

| **Common Tokens** | **States Invalidated** |
|---|---|
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Bound shaders and pipelines |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_CONSTANT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Push constant data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Push constant data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Push data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Push data |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Index buffer |
| [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_VERTEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) | Vertex buffer |

Table 1. Indirect Execution State Invalidation

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsEXT.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, Indirection

### Conditional Rendering

vkCmdExecuteGeneratedCommandsEXT is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGeneratedCommandsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoEXT.html)
