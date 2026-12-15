[**VkIndirectCommandsStreamNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsStreamNV.html) — Structure specifying input streams for generated command tokens

The `VkIndirectCommandsStreamNV` structure specifies the input data for one or more tokens at processing time.

```c
// Provided by VK_NV_device_generated_commands
typedef struct VkIndirectCommandsStreamNV {
    VkBuffer buffer;
    VkDeviceSize offset;
} VkIndirectCommandsStreamNV;
```

## Members

- `buffer` specifies the [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) storing the functional arguments for each sequence. These arguments **can** be written by the device.
- `offset` specifies an offset into `buffer` where the arguments start.

### Valid Usage

- The `buffer`’s usage flag **must** have the [VK\_BUFFER\_USAGE\_INDIRECT\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) bit set
- The `offset` **must** be aligned to `VkPhysicalDeviceDeviceGeneratedCommandsPropertiesNV`::`minIndirectCommandsBufferOffsetAlignment`
- If `buffer` is non-sparse then it **must** be bound completely and contiguously to a single `VkDeviceMemory` object

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkGeneratedCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsInfoNV.html)
