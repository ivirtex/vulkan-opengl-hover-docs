[**VkAccelerationStructureCreateInfo2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfo2KHR.html) — Structure specifying the parameters of a newly created acceleration structure object using a device address

The `VkAccelerationStructureCreateInfo2KHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure with VK_KHR_device_address_commands
typedef struct VkAccelerationStructureCreateInfo2KHR {
    VkStructureType sType;
    const void* pNext;
    VkAccelerationStructureCreateFlagsKHR createFlags;
    VkDeviceAddressRangeKHR addressRange;
    VkAddressCommandFlagsKHR addressFlags;
    VkAccelerationStructureTypeKHR type;
} VkAccelerationStructureCreateInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `createFlags` is a bitmask of [VkAccelerationStructureCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) specifying additional creation parameters of the acceleration structure.
- `addressRange` is a [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) structure defining the size required for the acceleration structure and its starting address.
- `addressFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the flags for the address range.
- `type` is a [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) value specifying the type of acceleration structure that will be created.

## Description

Applications **should** create an acceleration structure with a specific [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) other than [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

> [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is intended to be used by API translation layers. This can be used at acceleration structure creation time in cases where the actual acceleration structure type (top, mid-level, or bottom) is not yet known. The actual acceleration structure type must be specified as [VK\_ACCELERATION\_STRUCTURE\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), [VK\_ACCELERATION\_STRUCTURE\_TYPE\_MID\_LEVEL\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), [VK\_ACCELERATION\_STRUCTURE\_TYPE\_TOP\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) or [VK\_ACCELERATION\_STRUCTURE\_TYPE\_BOTTOM\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) when the build is performed.

During replay, if `createFlags` includes [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html), `addressRange.address` **must** be an address used to create an identical acceleration structure on the same implementation. The address **must** be in the range of an identically created [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) at the same offset.

Applications **should** avoid creating acceleration structures with application-provided addresses and implementation-provided addresses in the same process, to reduce the likelihood of [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) errors.

> The expected usage for this is that a trace capture/replay tool will add the [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag and [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) to all buffers used as storage for an acceleration structure with [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) included in `createFlags`. This also means that the tool will need to add [VK\_MEMORY\_ALLOCATE\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) to memory allocations to allow the [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) flag to be set where the application may not have otherwise required it. During capture the tool will save the queried opaque device addresses in the trace. During replay, the buffers will be created specifying the original address so any address values stored in the trace data will remain valid.
>
> Implementations are expected to separate such buffers in the GPU address space so normal allocations will avoid using these addresses. Applications and tools should avoid mixing application-provided and implementation-provided addresses for buffers created with [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), to avoid address space allocation conflicts.

If the acceleration structure will be the target of a build operation, the required size for an acceleration structure **can** be queried with [vkGetAccelerationStructureBuildSizesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureBuildSizesKHR.html). If the acceleration structure is going to be the target of a copy, [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) **can** be used to obtain the size required depending on the type of copy.

If the acceleration structure will be the target of a build operation with [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) it **must** include [VK\_ACCELERATION\_STRUCTURE\_CREATE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) in `createFlags` and include [VkAccelerationStructureMotionInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInfoNV.html) as an extension structure in `pNext` with the number of instances as metadata for the object.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfo2KHR.html#_description)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAccelerationStructureCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagsKHR.html), [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateAccelerationStructure2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructure2KHR.html)
