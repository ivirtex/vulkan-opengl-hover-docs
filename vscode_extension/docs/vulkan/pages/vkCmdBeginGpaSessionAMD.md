[**vkCmdBeginGpaSessionAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSessionAMD.html) — Begin a GPA session

To begin a GPA session, call:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkCmdBeginGpaSessionAMD(
    VkCommandBuffer commandBuffer,
    VkGpaSessionAMD gpaSession);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `gpaSession` is the handle of the GPA session to begin.

### Valid Usage

- If `gpaSession` has been used previously to begin and end a session, [vkResetGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetGpaSessionAMD.html) **must** have first been called
- If another GPA session has been started with `vkCmdBeginGpaSessionAMD` in `commandBuffer`, it **must** have been ended using [vkCmdEndGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndGpaSessionAMD.html) before this call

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

vkCmdBeginGpaSessionAMD is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
