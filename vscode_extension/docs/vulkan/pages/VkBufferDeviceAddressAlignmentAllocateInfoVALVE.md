[**VkBufferDeviceAddressAlignmentAllocateInfoVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html) — Specify minimum buffer device address alignment

The [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html) structure is defined as:

```c
// Provided by VK_VALVE_buffer_device_address_allocation_alignment
typedef struct VkBufferDeviceAddressAlignmentAllocateInfoVALVE {
    VkStructureType sType;
    void* pNext;
    uint32_t alignment;
} VkBufferDeviceAddressAlignmentAllocateInfoVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `alignment` is the minimum alignment that the implementation **must** allocate for any buffer device addresses.

## Description

If this struct is not present in a `pNext` chain, `alignment` is assumed to be 0. If `alignment` is 0, this alignment request is ignored.

### Valid Usage

- If `alignment` is not 0, it **must** be a power-of-two
- If `alignment` is not 0, [`bufferDeviceAddressAllocationAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressAllocationAlignment) **must** be enabled
- `alignment` **must** be less-than or equal-to [`maxBufferDeviceAddressAllocationAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxBufferDeviceAddressAllocationAlignment)

## See Also

[VK\_VALVE\_buffer\_device\_address\_allocation\_alignment](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_buffer_device_address_allocation_alignment.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
