[**vkCmdCopyGpaSessionResultsAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyGpaSessionResultsAMD.html) — Copying GPA session results

To copy the results of a GPA session into another, call:

```c
// Provided by VK_AMD_gpa_interface
void vkCmdCopyGpaSessionResultsAMD(
    VkCommandBuffer commandBuffer,
    VkGpaSessionAMD gpaSession);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `gpaSession` is the handle of the GPA session that is the destination of the copy.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_TRANSFER\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdCopyGpaSessionResultsAMD is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
