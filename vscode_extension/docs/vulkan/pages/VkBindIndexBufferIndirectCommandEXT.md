[**VkBindIndexBufferIndirectCommandEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBufferIndirectCommandEXT.html) — Structure specifying input data for a single index buffer command token

The `VkBindIndexBufferIndirectCommandEXT` structure specifies the input data for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token.

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkBindIndexBufferIndirectCommandEXT {
    VkDeviceAddress bufferAddress;
    uint32_t size;
    VkIndexType indexType;
} VkBindIndexBufferIndirectCommandEXT;
```

## Members

- `bufferAddress` specifies a physical address of the [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) used as index buffer.
- `size` is the byte size range which is available for this operation from the provided address.
- `indexType` is a [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) value specifying how indices are treated.

### Valid Usage

- The buffer’s usage flags from which the address was acquired **must** have the [VK\_BUFFER\_USAGE\_INDEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) bit set
- The `bufferAddress` **must** be aligned to the [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) of the `indexType` used
- `indexType` **must** not be [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- If `indexType` is [VK\_INDEX\_TYPE\_UINT8](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), the [`indexTypeUint8`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indexTypeUint8) feature **must** be enabled

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
