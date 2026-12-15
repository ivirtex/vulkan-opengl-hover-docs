[**VkAddressCommandFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) — Bitmask specifying address copy parameters

Bits which **can** be set in a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) mask are:

```c
// Provided by VK_KHR_device_address_commands
typedef enum VkAddressCommandFlagBitsKHR {
    VK_ADDRESS_COMMAND_PROTECTED_BIT_KHR = 0x00000001,
    VK_ADDRESS_COMMAND_FULLY_BOUND_BIT_KHR = 0x00000002,
    VK_ADDRESS_COMMAND_STORAGE_BUFFER_USAGE_BIT_KHR = 0x00000004,
    VK_ADDRESS_COMMAND_UNKNOWN_STORAGE_BUFFER_USAGE_BIT_KHR = 0x00000008,
  // Provided by VK_KHR_device_address_commands with VK_EXT_transform_feedback
    VK_ADDRESS_COMMAND_TRANSFORM_FEEDBACK_BUFFER_USAGE_BIT_KHR = 0x00000010,
  // Provided by VK_KHR_device_address_commands with VK_EXT_transform_feedback
    VK_ADDRESS_COMMAND_UNKNOWN_TRANSFORM_FEEDBACK_BUFFER_USAGE_BIT_KHR = 0x00000020,
} VkAddressCommandFlagBitsKHR;
```

## Description

- [VK\_ADDRESS\_COMMAND\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that an address range is allocated from protected memory.
- [VK\_ADDRESS\_COMMAND\_FULLY\_BOUND\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that an address range will be fully bound to physical memory when accessed.
- [VK\_ADDRESS\_COMMAND\_STORAGE\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that all buffers containing any part of an address range were created with the [VK\_BUFFER\_USAGE\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage.
- [VK\_ADDRESS\_COMMAND\_UNKNOWN\_STORAGE\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that whether buffers containing any part of an address range were created with [VK\_BUFFER\_USAGE\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage or not is unknown.
- [VK\_ADDRESS\_COMMAND\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that all buffers containing any part of an address range are allocated with the [VK\_BUFFER\_USAGE\_TRANSFORM\_FEEDBACK\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage.
- [VK\_ADDRESS\_COMMAND\_UNKNOWN\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) specifies that whether buffers containing any part of an address range were created with [VK\_BUFFER\_USAGE\_TRANSFORM\_FEEDBACK\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage or not is unknown.

If neither [VK\_ADDRESS\_COMMAND\_STORAGE\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) nor [VK\_ADDRESS\_COMMAND\_UNKNOWN\_STORAGE\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) are specified, the address range **must** not be aliased with any buffer allocated with the [VK\_BUFFER\_USAGE\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html). If neither [VK\_ADDRESS\_COMMAND\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) nor [VK\_ADDRESS\_COMMAND\_UNKNOWN\_TRANSFORM\_FEEDBACK\_BUFFER\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagBitsKHR.html) are specified, the address range **must** not be aliased with any buffer allocated with the [VK\_BUFFER\_USAGE\_TRANSFORM\_FEEDBACK\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html).

> Buffers can return overlapping address ranges if they are bound to overlapping ranges of a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object. Applications should ensure that if they do this kind of aliasing, that they consistently either include or do not include [VK\_BUFFER\_USAGE\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) and [VK\_BUFFER\_USAGE\_TRANSFORM\_FEEDBACK\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) on aliased buffers when considering these flags.

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html)
