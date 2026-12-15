[**VkDeviceAddressRangeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) — Structure specifying a device address range

A device address range indicates a sized range of device memory.

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkDeviceAddressRangeKHR {
    VkDeviceAddress address;
    VkDeviceSize size;
} VkDeviceAddressRangeKHR;
```

```c
// Provided by VK_EXT_descriptor_heap
// Equivalent to VkDeviceAddressRangeKHR
typedef VkDeviceAddressRangeKHR VkDeviceAddressRangeEXT;
```

## Members

- `address` is 0 or a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) specifying the start of the range.
- `size` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) specifying the size of the range.

### Valid Usage

- If `size` is not 0, `address` **must** not be 0
- The sum of `address` and `size` **must** be less than or equal to the sum of an address retrieved from a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) and the value of [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`size` used to create that [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html)
