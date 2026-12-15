[**vkCmdCopyTensorARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyTensorARM.html) — Copy data between tensors

To copy data between tensor objects, call:

```c
// Provided by VK_ARM_tensors
void vkCmdCopyTensorARM(
    VkCommandBuffer commandBuffer,
    const VkCopyTensorInfoARM* pCopyTensorInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pCopyTensorInfo` is a pointer to a [VkCopyTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html) structure describing the copy parameters.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCopyTensorARM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html)
