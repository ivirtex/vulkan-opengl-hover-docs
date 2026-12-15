[**VkIndirectCommandsVertexBufferTokenEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsVertexBufferTokenEXT.html) — Structure specifying layout token info for a single vertex buffer command token

The `VkIndirectCommandsVertexBufferTokenEXT` structure specifies the layout token info for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_VERTEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token.

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectCommandsVertexBufferTokenEXT {
    uint32_t vertexBindingUnit;
} VkIndirectCommandsVertexBufferTokenEXT;
```

## Members

- `vertexBindingUnit` is the vertex input binding number to be bound.

### Valid Usage

- `vertexBindingUnit` **must** be less than the total number of vertex input bindings in use by the current graphics state

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsTokenDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenDataEXT.html)
