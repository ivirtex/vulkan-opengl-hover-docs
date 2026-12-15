[**VkIndirectCommandsInputModeFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagBitsEXT.html) — Bitmask specifying allowed usage of an indirect commands layout

Bits which are set in [VkIndirectCommandsIndexBufferTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsIndexBufferTokenEXT.html)::`mode`, specifying how an index buffer is used, are:

```c
// Provided by VK_EXT_device_generated_commands
typedef enum VkIndirectCommandsInputModeFlagBitsEXT {
    VK_INDIRECT_COMMANDS_INPUT_MODE_VULKAN_INDEX_BUFFER_EXT = 0x00000001,
    VK_INDIRECT_COMMANDS_INPUT_MODE_DXGI_INDEX_BUFFER_EXT = 0x00000002,
} VkIndirectCommandsInputModeFlagBitsEXT;
```

## Description

- [VK\_INDIRECT\_COMMANDS\_INPUT\_MODE\_VULKAN\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagBitsEXT.html) specifies that the indirect buffer contains [VkBindIndexBufferIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBufferIndirectCommandEXT.html).
- [VK\_INDIRECT\_COMMANDS\_INPUT\_MODE\_DXGI\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagBitsEXT.html) specifies that the indirect buffer contains `D3D12_INDEX_BUFFER_VIEW`.

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsIndexBufferTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsIndexBufferTokenEXT.html), [VkIndirectCommandsInputModeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagsEXT.html)
