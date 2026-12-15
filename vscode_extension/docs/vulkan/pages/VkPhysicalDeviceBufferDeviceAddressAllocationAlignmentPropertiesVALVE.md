[**VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE.html) — Structure describing maximum alignment request on buffer device addresses

The `VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE` structure is defined as:

```c
// Provided by VK_VALVE_buffer_device_address_allocation_alignment
typedef struct VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE {
    VkStructureType sType;
    void* pNext;
    uint32_t maxBufferDeviceAddressAllocationAlignment;
} VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxBufferDeviceAddressAllocationAlignment` indicates the maximum alignment which **can** be requested when allocating buffer device addresses.

## Description

If the implementation already requires device memory allocation alignments greater-or-equal to the minimum limit of 64 KiB, implementations **should** not advertise a larger limit than what the implementation already uses internally, effectively making this extension a no-op, while letting the application have some guarantees for returned device addresses.

If the `VkPhysicalDeviceBufferDeviceAddressAllocationAlignmentPropertiesVALVE` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_VALVE\_buffer\_device\_address\_allocation\_alignment](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_buffer_device_address_allocation_alignment.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
