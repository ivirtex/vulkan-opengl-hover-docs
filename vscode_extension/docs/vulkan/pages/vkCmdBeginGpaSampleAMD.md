[**vkCmdBeginGpaSampleAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSampleAMD.html) — Beginning a sample

To begin a GPA sample, call:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkCmdBeginGpaSampleAMD(
    VkCommandBuffer commandBuffer,
    VkGpaSessionAMD gpaSession,
    const VkGpaSampleBeginInfoAMD* pGpaSampleBeginInfo,
    uint32_t* pSampleID);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `gpaSession` is the handle of the GPA session to record the sample.
- `pGpaSampleBeginInfo` is a pointer to a [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html) structure describing the sample parameters.
- `pSampleID` is the unique sample ID returned for this sample.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdBeginGpaSampleAMD is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
