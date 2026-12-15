[**VkDeviceOrHostAddressConstKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html) — Union specifying a const device or host address

The `VkDeviceOrHostAddressConstKHR` union is defined as:

```c
// Provided by VK_KHR_acceleration_structure, VK_EXT_cooperative_vector, VK_NV_cooperative_vector
typedef union VkDeviceOrHostAddressConstKHR {
    VkDeviceAddress deviceAddress;
    const void* hostAddress;
} VkDeviceOrHostAddressConstKHR;
```

## Members

- `deviceAddress` is a buffer device address as returned by the [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html) command.
- `hostAddress` is a const host memory address.
