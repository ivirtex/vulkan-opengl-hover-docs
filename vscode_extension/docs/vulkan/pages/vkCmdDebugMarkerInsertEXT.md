[**vkCmdDebugMarkerInsertEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDebugMarkerInsertEXT.html) — Insert a marker label into a command buffer

A single marker label can be inserted into a command buffer by calling:

```c
// Provided by VK_EXT_debug_marker
void vkCmdDebugMarkerInsertEXT(
    VkCommandBuffer commandBuffer,
    const VkDebugMarkerMarkerInfoEXT* pMarkerInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pMarkerInfo` is a pointer to a [VkDebugMarkerMarkerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugMarkerMarkerInfoEXT.html) structure specifying the parameters of the marker to insert.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Both
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT, VK\_QUEUE\_OPTICAL\_FLOW\_BIT\_NV, VK\_QUEUE\_TRANSFER\_BIT, VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** State

### Conditional Rendering

vkCmdDebugMarkerInsertEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_debug\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_marker.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDebugMarkerMarkerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugMarkerMarkerInfoEXT.html)
