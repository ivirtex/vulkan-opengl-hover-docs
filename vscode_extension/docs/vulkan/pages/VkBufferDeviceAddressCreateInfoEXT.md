[**VkBufferDeviceAddressCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressCreateInfoEXT.html) — Request a specific address for a buffer

To request a specific device address for a buffer, add a `VkBufferDeviceAddressCreateInfoEXT` structure to the `pNext` chain of the [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html) structure. The `VkBufferDeviceAddressCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_buffer_device_address
typedef struct VkBufferDeviceAddressCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDeviceAddress deviceAddress;
} VkBufferDeviceAddressCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `deviceAddress` is the device address requested for the buffer.

## Description

If `deviceAddress` is zero, no specific address is requested.

If `deviceAddress` is not zero, then it **must** be an address retrieved from an identically created buffer on the same implementation. The buffer **must** also be bound to an identically created `VkDeviceMemory` object.

If this structure is not present, it is as if `deviceAddress` is zero.

Applications **should** avoid creating buffers with application-provided addresses and implementation-provided addresses in the same process, to reduce the likelihood of [VK\_ERROR\_INVALID\_DEVICE\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) errors.

## See Also

[VK\_EXT\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_buffer_device_address.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
