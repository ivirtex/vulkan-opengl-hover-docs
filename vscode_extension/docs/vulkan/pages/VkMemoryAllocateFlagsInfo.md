[**VkMemoryAllocateFlagsInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagsInfo.html) — Structure controlling how many instances of memory will be allocated

If the `pNext` chain of [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) includes a `VkMemoryAllocateFlagsInfo` structure, then that structure includes flags and a device mask controlling how many instances of the memory will be allocated.

The `VkMemoryAllocateFlagsInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkMemoryAllocateFlagsInfo {
    VkStructureType sType;
    const void* pNext;
    VkMemoryAllocateFlags flags;
    uint32_t deviceMask;
} VkMemoryAllocateFlagsInfo;
```

```c
// Provided by VK_KHR_device_group
// Equivalent to VkMemoryAllocateFlagsInfo
typedef VkMemoryAllocateFlagsInfo VkMemoryAllocateFlagsInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkMemoryAllocateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBits.html) controlling the allocation.
- `deviceMask` is a mask of physical devices in the logical device, indicating that memory **must** be allocated on each device in the mask, if [VK\_MEMORY\_ALLOCATE\_DEVICE\_MASK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) is set in `flags`.

## Description

If [VK\_MEMORY\_ALLOCATE\_DEVICE\_MASK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) is not set, the number of instances allocated depends on whether [VK\_MEMORY\_HEAP\_MULTI\_INSTANCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) is set in the memory heap. If [VK\_MEMORY\_HEAP\_MULTI\_INSTANCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) is set, then memory is allocated for every physical device in the logical device (as if `deviceMask` has bits set for all device indices). If [VK\_MEMORY\_HEAP\_MULTI\_INSTANCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) is not set, then a single instance of memory is allocated (as if `deviceMask` is set to one).

On some implementations, allocations from a multi-instance heap **may** consume memory on all physical devices even if the `deviceMask` excludes some devices. If [VkPhysicalDeviceGroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGroupProperties.html)::`subsetAllocation` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then memory is only consumed for the devices in the device mask.

> In practice, most allocations on a multi-instance heap will be allocated across all physical devices. Unicast allocation support is an optional optimization for a minority of allocations.

### Valid Usage

- If [VK\_MEMORY\_ALLOCATE\_DEVICE\_MASK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) is set, `deviceMask` **must** be a valid device mask
- If [VK\_MEMORY\_ALLOCATE\_DEVICE\_MASK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) is set, `deviceMask` **must** not be zero
- If the allocation is performing a memory import operation, then `flags` **must** not contain [VK\_MEMORY\_ALLOCATE\_ZERO\_INITIALIZE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)
- If the allocation uses protected memory, then `flags` **must** not contain [VK\_MEMORY\_ALLOCATE\_ZERO\_INITIALIZE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)

## See Also

[VK\_KHR\_device\_group](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkMemoryAllocateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
