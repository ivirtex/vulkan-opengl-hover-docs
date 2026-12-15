[**VkCommandBufferLevel**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html) — Enumerant specifying a command buffer level

Possible values of [VkCommandBufferAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferAllocateInfo.html)::`level`, specifying the command buffer level, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkCommandBufferLevel {
    VK_COMMAND_BUFFER_LEVEL_PRIMARY = 0,
    VK_COMMAND_BUFFER_LEVEL_SECONDARY = 1,
} VkCommandBufferLevel;
```

## Description

- [VK\_COMMAND\_BUFFER\_LEVEL\_PRIMARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html) specifies a [primary command buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers).
- [VK\_COMMAND\_BUFFER\_LEVEL\_SECONDARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html) specifies a [secondary command buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-secondary).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBufferAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferAllocateInfo.html)
