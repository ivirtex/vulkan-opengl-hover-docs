[**vkCmdDispatchGraphIndirectCountAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectCountAMDX.html) — Dispatch an execution graph with all parameters read on the device

To record an execution graph dispatch with all parameters read on device, call:

```c
// Provided by VK_AMDX_shader_enqueue
void vkCmdDispatchGraphIndirectCountAMDX(
    VkCommandBuffer commandBuffer,
    VkDeviceAddress scratch,
    VkDeviceSize scratchSize,
    VkDeviceAddress countInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `scratch` is the address of scratch memory to be used.
- `scratchSize` is a range in bytes of scratch memory to be used.
- `countInfo` is a device address of a [VkDispatchGraphCountInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphCountInfoAMDX.html) structure defining the nodes which will be initially executed.

## Description

When this command is executed, the nodes specified in `countInfo` are executed. Nodes executed as part of this command are not implicitly synchronized in any way against each other once they are dispatched.

For this command, all pointers in substructures are treated as device pointers and read during device execution of this command. The allocation and contents of these pointers only need to be valid during device execution. All of these addresses will be read in the [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage with the [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) access flag.

Execution of this command **may** modify any memory locations in the range \[`scratch`,`scratch` + `scratchSize`). Accesses to this memory range are performed in the [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage with the [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) and [VK\_ACCESS\_2\_SHADER\_STORAGE\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) access flags.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectCountAMDX.html#_description)

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDispatchGraphIndirectCountAMDX is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
