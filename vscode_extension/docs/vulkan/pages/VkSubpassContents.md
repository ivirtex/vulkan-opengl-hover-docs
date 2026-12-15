[**VkSubpassContents**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) — Specify how commands in the first subpass of a render pass are provided

Possible values of [vkCmdBeginRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html)::`contents`, specifying how the commands in the first subpass will be provided, are:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkSubpassContents {
    VK_SUBPASS_CONTENTS_INLINE = 0,
    VK_SUBPASS_CONTENTS_SECONDARY_COMMAND_BUFFERS = 1,
  // Provided by VK_KHR_maintenance7
    VK_SUBPASS_CONTENTS_INLINE_AND_SECONDARY_COMMAND_BUFFERS_KHR = 1000451000,
  // Provided by VK_EXT_nested_command_buffer
    VK_SUBPASS_CONTENTS_INLINE_AND_SECONDARY_COMMAND_BUFFERS_EXT = VK_SUBPASS_CONTENTS_INLINE_AND_SECONDARY_COMMAND_BUFFERS_KHR,
} VkSubpassContents;
```

## Description

- [VK\_SUBPASS\_CONTENTS\_INLINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) specifies that the contents of the subpass will be recorded inline in the primary command buffer, and secondary command buffers **must** not be executed within the subpass.
- [VK\_SUBPASS\_CONTENTS\_SECONDARY\_COMMAND\_BUFFERS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) specifies that the contents are recorded in secondary command buffers that will be called from the primary command buffer, and [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) is the only valid command in the command buffer until [vkCmdNextSubpass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass.html) or [vkCmdEndRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass.html).
- [VK\_SUBPASS\_CONTENTS\_INLINE\_AND\_SECONDARY\_COMMAND\_BUFFERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) specifies that the contents of the subpass **can** be recorded both inline and in secondary command buffers executed from this command buffer with [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSubpassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfo.html), [vkCmdBeginRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html), [vkCmdNextSubpass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass.html)
