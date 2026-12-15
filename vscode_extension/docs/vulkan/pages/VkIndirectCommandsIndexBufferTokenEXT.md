[**VkIndirectCommandsIndexBufferTokenEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsIndexBufferTokenEXT.html) — Structure specifying layout token info for a single index buffer command token

The `VkIndirectCommandsIndexBufferTokenEXT` structure specifies the layout token info for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token.

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectCommandsIndexBufferTokenEXT {
    VkIndirectCommandsInputModeFlagBitsEXT mode;
} VkIndirectCommandsIndexBufferTokenEXT;
```

## Members

- `mode` specifies the mode to use with this token.

## Description

This allows for easy layering of Vulkan atop other APIs. When [VK\_INDIRECT\_COMMANDS\_INPUT\_MODE\_DXGI\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagBitsEXT.html) is specified, the indirect buffer can contain a `D3D12_INDEX_BUFFER_VIEW` instead of [VkBindIndexBufferIndirectCommandEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBufferIndirectCommandEXT.html) as D3D’s DXGI format value is mapped to the [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html). It works as both structs are otherwise binary compatible.

### Valid Usage

- `mode` **must** be non-zero
- `mode` **must** be one of the bits supported in [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`supportedIndirectCommandsInputModes`

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsInputModeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsInputModeFlagBitsEXT.html), [VkIndirectCommandsTokenDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenDataEXT.html)
