[**VkStridedDeviceAddressRegionKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html) — Structure specifying a region of device addresses with a stride

The `VkStridedDeviceAddressRegionKHR` structure is defined as:

```c
// Provided by VK_KHR_ray_tracing_pipeline
typedef struct VkStridedDeviceAddressRegionKHR {
    VkDeviceAddress deviceAddress;
    VkDeviceSize stride;
    VkDeviceSize size;
} VkStridedDeviceAddressRegionKHR;
```

## Members

- `deviceAddress` is the device address (as returned by the [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html) command) at which the region starts, or zero if the region is unused.
- `stride` is the byte stride between consecutive elements.
- `size` is the size in bytes of the region starting at `deviceAddress`.

### Valid Usage

- If `size` is not zero, all addresses between `deviceAddress` and `deviceAddress` + `size` - 1 **must** be in the buffer device address range of the same buffer
- If `size` is not zero, `stride` **must** be less than or equal to the size of the buffer from which `deviceAddress` was queried

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [vkCmdTraceRaysIndirectKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysIndirectKHR.html), [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html)
