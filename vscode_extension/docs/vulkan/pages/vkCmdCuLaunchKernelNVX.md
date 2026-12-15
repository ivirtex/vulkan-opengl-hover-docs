[**vkCmdCuLaunchKernelNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCuLaunchKernelNVX.html) — Stub description of vkCmdCuLaunchKernelNVX

There is currently no specification language written for this command. This section acts only as placeholder and to avoid dead links in the Specification and reference pages.

```c
// Provided by VK_NVX_binary_import
void vkCmdCuLaunchKernelNVX(
    VkCommandBuffer commandBuffer,
    const VkCuLaunchInfoNVX* pLaunchInfo);
```

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCuLaunchKernelNVX is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NVX\_binary\_import](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_binary_import.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCuLaunchInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuLaunchInfoNVX.html)
