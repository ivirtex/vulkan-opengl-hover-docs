[**vkCmdOpticalFlowExecuteNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdOpticalFlowExecuteNV.html) — Calculate optical flow vectors

Default direction of flow estimation is forward which calculates the optical flow from input frame to reference frame. Optionally backward flow estimation can be additionally calculated. An output flow vector (Vx, Vy) means that current pixel (x, y) of input frame can be found at location (x+Vx, y+Vy) in reference frame. A backward flow vector (Vx, Vy) means that current pixel (x, y) of reference frame can be found at location (x+Vx, y+Vy) in input frame.

To calculate optical flow vectors from two input frames, call:

```c
// Provided by VK_NV_optical_flow
void vkCmdOpticalFlowExecuteNV(
    VkCommandBuffer commandBuffer,
    VkOpticalFlowSessionNV session,
    const VkOpticalFlowExecuteInfoNV* pExecuteInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `session` is the optical flow session object on which this command is operating.
- `pExecuteInfo` is a pointer to a [VkOpticalFlowExecuteInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html) structure.

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_OPTICAL\_FLOW\_BIT\_NV
- **Command Type** Action

### Conditional Rendering

vkCmdOpticalFlowExecuteNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkOpticalFlowExecuteInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowExecuteInfoNV.html), [VkOpticalFlowSessionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionNV.html)
