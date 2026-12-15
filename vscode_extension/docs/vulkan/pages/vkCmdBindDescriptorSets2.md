[**vkCmdBindDescriptorSets2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorSets2.html) — Binds descriptor sets to a command buffer

To bind one or more descriptor sets to a command buffer, call:

```c
// Provided by VK_VERSION_1_4
void vkCmdBindDescriptorSets2(
    VkCommandBuffer commandBuffer,
    const VkBindDescriptorSetsInfo* pBindDescriptorSetsInfo);
```

```c
// Provided by VK_KHR_maintenance6
// Equivalent to vkCmdBindDescriptorSets2
void vkCmdBindDescriptorSets2KHR(
    VkCommandBuffer commandBuffer,
    const VkBindDescriptorSetsInfo* pBindDescriptorSetsInfo);
```

## Parameters

- `commandBuffer` is the command buffer that the descriptor sets will be bound to.
- `pBindDescriptorSetsInfo` is a pointer to a `VkBindDescriptorSetsInfo` structure.

### Valid Usage

- If `commandBuffer` is a secondary command buffer, it **must** have begun with [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)::`pSamplerHeapBindInfo` equal to `NULL`
- If `commandBuffer` is a secondary command buffer, it **must** have begun with [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)::`pResourceHeapBindInfo` equal to `NULL`

<!--THE END-->

- Each bit in `pBindDescriptorSetsInfo->stageFlags` **must** be a stage supported by the `commandBuffer`’s parent `VkCommandPool`’s queue family

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindDescriptorSets2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBindDescriptorSetsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorSetsInfo.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
