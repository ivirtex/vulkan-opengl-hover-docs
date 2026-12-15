[**vkCmdSetCheckpointNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCheckpointNV.html) — Insert diagnostic checkpoint in command stream

Device diagnostic checkpoints are inserted into the command stream by calling [vkCmdSetCheckpointNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCheckpointNV.html).

```c
// Provided by VK_NV_device_diagnostic_checkpoints
void vkCmdSetCheckpointNV(
    VkCommandBuffer commandBuffer,
    const void* pCheckpointMarker);
```

## Parameters

- `commandBuffer` is the command buffer that will receive the marker.
- `pCheckpointMarker` is an opaque application-provided value that will be associated with the checkpoint.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdSetCheckpointNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_device\_diagnostic\_checkpoints](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostic_checkpoints.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
