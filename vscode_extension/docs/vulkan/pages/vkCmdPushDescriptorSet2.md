[**vkCmdPushDescriptorSet2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet2.html) — Pushes descriptor updates into a command buffer

To push descriptor updates into a command buffer, call:

```c
// Provided by VK_VERSION_1_4
void vkCmdPushDescriptorSet2(
    VkCommandBuffer commandBuffer,
    const VkPushDescriptorSetInfo* pPushDescriptorSetInfo);
```

```c
// Provided by VK_KHR_maintenance6 with VK_KHR_push_descriptor
// Equivalent to vkCmdPushDescriptorSet2
void vkCmdPushDescriptorSet2KHR(
    VkCommandBuffer commandBuffer,
    const VkPushDescriptorSetInfo* pPushDescriptorSetInfo);
```

## Parameters

- `commandBuffer` is the command buffer that the descriptors will be recorded in.
- `pPushDescriptorSetInfo` is a pointer to a `VkPushDescriptorSetInfo` structure.

### Valid Usage

- If `commandBuffer` is a secondary command buffer, it **must** have begun with [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)::`pSamplerHeapBindInfo` equal to `NULL`
- If `commandBuffer` is a secondary command buffer, it **must** have begun with [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)::`pResourceHeapBindInfo` equal to `NULL`

<!--THE END-->

- Each bit in `pPushDescriptorSetInfo->stageFlags` **must** be a stage supported by the `commandBuffer`’s parent `VkCommandPool`’s queue family
- If the [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) extension is not enabled, [`pushDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pushDescriptor) **must** be enabled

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

vkCmdPushDescriptorSet2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html), [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPushDescriptorSetInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetInfo.html)
