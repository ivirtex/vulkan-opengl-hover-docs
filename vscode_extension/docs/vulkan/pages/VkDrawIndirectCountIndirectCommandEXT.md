[**VkDrawIndirectCountIndirectCommandEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCountIndirectCommandEXT.html) — Structure specifying input data for a single draw-type command token

The `VkDrawIndirectCountIndirectCommandEXT` structure specifies the input data for all draw-type tokens.

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkDrawIndirectCountIndirectCommandEXT {
    VkDeviceAddress bufferAddress;
    uint32_t stride;
    uint32_t commandCount;
} VkDrawIndirectCountIndirectCommandEXT;
```

## Members

- `bufferAddress` specifies a physical address of the [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) used for draw commands.
- `stride` is the byte size stride for the command arguments.
- `commandCount` is the number of commands to execute.

## Description

The corresponding indirect draw structure data will be read from the buffer address.

### Valid Usage

- The buffer’s usage flag from which the address was acquired **must** have the [VK\_BUFFER\_USAGE\_INDIRECT\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) bit set

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
