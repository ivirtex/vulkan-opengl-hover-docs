[**VkDeviceOrHostAddressConstAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstAMDX.html) — Union specifying a const device or host address

The `VkDeviceOrHostAddressConstAMDX` union is defined as:

```c
// Provided by VK_AMDX_shader_enqueue
typedef union VkDeviceOrHostAddressConstAMDX {
    VkDeviceAddress deviceAddress;
    const void* hostAddress;
} VkDeviceOrHostAddressConstAMDX;
```

## Members

- `deviceAddress` is a buffer device address as returned by the [vkGetBufferDeviceAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddressKHR.html) command.
- `hostAddress` is a const host memory address.

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDispatchGraphCountInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphCountInfoAMDX.html), [VkDispatchGraphInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphInfoAMDX.html)
