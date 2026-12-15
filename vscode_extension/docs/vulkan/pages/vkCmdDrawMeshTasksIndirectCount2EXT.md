[**vkCmdDrawMeshTasksIndirectCount2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCount2EXT.html) — Perform an indirect mesh tasks draw with the draw count sourced from an address range

To record an indirect mesh tasks drawing command with the draw count sourced from an address range, call:

```c
// Provided by VK_KHR_device_address_commands with (VK_KHR_draw_indirect_count or VK_VERSION_1_2) and VK_EXT_mesh_shader
void vkCmdDrawMeshTasksIndirectCount2EXT(
    VkCommandBuffer commandBuffer,
    const VkDrawIndirectCount2InfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pInfo` is a pointer to a [VkDrawIndirectCount2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCount2InfoKHR.html) structure defining parameters of this command.

## Description

`vkCmdDrawMeshTasksIndirectCount2EXT` behaves similarly to [vkCmdDrawMeshTasksIndirect2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirect2EXT.html) except that the draw count is read by the device from an address range during execution. The command will read an unsigned 32-bit integer from `pInfo->countAddressRange` and use this as the draw count.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCount2EXT.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDrawMeshTasksIndirectCount2EXT is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_mesh\_shader](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mesh_shader.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDrawIndirectCount2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCount2InfoKHR.html)
