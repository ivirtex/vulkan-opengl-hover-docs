[**VkBufferDeviceAddressInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html) — Structure specifying the buffer to query an address for

The `VkBufferDeviceAddressInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkBufferDeviceAddressInfo {
    VkStructureType sType;
    const void* pNext;
    VkBuffer buffer;
} VkBufferDeviceAddressInfo;
```

```c
// Provided by VK_KHR_buffer_device_address
// Equivalent to VkBufferDeviceAddressInfo
typedef VkBufferDeviceAddressInfo VkBufferDeviceAddressInfoKHR;
```

```c
// Provided by VK_EXT_buffer_device_address
// Equivalent to VkBufferDeviceAddressInfo
typedef VkBufferDeviceAddressInfo VkBufferDeviceAddressInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `buffer` specifies the buffer whose address is being queried.

### Valid Usage

- `buffer` **must** have been created with the [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

## See Also

[VK\_EXT\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_buffer_device_address.html), [VK\_KHR\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_buffer_device_address.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html), [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html), [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html), [vkGetBufferOpaqueCaptureAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferOpaqueCaptureAddress.html), [vkGetBufferOpaqueCaptureAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferOpaqueCaptureAddress.html)
