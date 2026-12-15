[**VkBindIndexBufferIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBufferIndirectCommandNV.html) — Structure specifying input data for a single index buffer command token

The `VkBindIndexBufferIndirectCommandNV` structure specifies the input data for the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_INDEX\_BUFFER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html) token.

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkBindIndexBufferIndirectCommandNV {
    VkDeviceAddress bufferAddress;
    uint32_t size;
    VkIndexType indexType;
} VkBindIndexBufferIndirectCommandNV;
```

## Members

- `bufferAddress` specifies a physical address of the [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) used as index buffer.
- `size` is the byte size range which is available for this operation from the provided address.
- `indexType` is a [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) value specifying how indices are treated. Instead of the Vulkan enum values, a custom `uint32_t` value **can** be mapped to [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) by specifying the `VkIndirectCommandsLayoutTokenNV`::`pIndexTypes` and `VkIndirectCommandsLayoutTokenNV`::`pIndexTypeValues` arrays.

### Valid Usage

- The buffer’s usage flag from which the address was acquired **must** have the [VK\_BUFFER\_USAGE\_INDEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) bit set
- The `bufferAddress` **must** be aligned to the `indexType` used

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
