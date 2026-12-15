[**vkCmdCudaLaunchKernelNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCudaLaunchKernelNV.html) — Dispatch compute work items

To record a CUDA kernel launch, call:

```c
// Provided by VK_NV_cuda_kernel_launch
void vkCmdCudaLaunchKernelNV(
    VkCommandBuffer commandBuffer,
    const VkCudaLaunchInfoNV* pLaunchInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pLaunchInfo` is a pointer to a [VkCudaLaunchInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaLaunchInfoNV.html) structure in which the grid (similar to workgroup) dimension, function handle and related arguments are defined.

## Description

When the command is executed, a global workgroup consisting of `gridDimX` × `gridDimY` × `gridDimZ` local workgroups is assembled.

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCudaLaunchKernelNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCudaLaunchInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaLaunchInfoNV.html)
