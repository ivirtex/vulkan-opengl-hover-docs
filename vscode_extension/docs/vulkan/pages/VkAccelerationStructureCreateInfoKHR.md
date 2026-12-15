[**VkAccelerationStructureCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html) — Structure specifying the parameters of a newly created acceleration structure object

The `VkAccelerationStructureCreateInfoKHR` structure is defined as:

> This functionality is superseded by [VkAccelerationStructureCreateInfo2KHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkAccelerationStructureCreateInfo2KHR). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-buffer-commands) for more information.

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureCreateInfoKHR {
    VkStructureType                          sType;
    const void*                              pNext;
    VkAccelerationStructureCreateFlagsKHR    createFlags;
    VkBuffer                                 buffer;
    VkDeviceSize                             offset;
    VkDeviceSize                             size;
    VkAccelerationStructureTypeKHR           type;
    VkDeviceAddress                          deviceAddress;
} VkAccelerationStructureCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `createFlags` is a bitmask of [VkAccelerationStructureCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) specifying additional creation parameters of the acceleration structure.
- `buffer` is the buffer on which the acceleration structure will be stored.
- `offset` is an offset in bytes from the base address of the buffer at which the acceleration structure will be stored, and **must** be a multiple of `256`.
- `size` is the size required for the acceleration structure.
- `type` is a [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) value specifying the type of acceleration structure that will be created.
- `deviceAddress` is the device address requested for the acceleration structure, obtained from [vkGetAccelerationStructureDeviceAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureDeviceAddressKHR.html), if the [`accelerationStructureCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-accelerationStructureCaptureReplay) feature is being used. If `deviceAddress` is zero, no specific address is requested.

## Description

Applications **should** avoid creating acceleration structures with application-provided addresses and implementation-provided addresses in the same process, to reduce the likelihood of [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) errors.

> The expected usage for this is that a trace capture/replay tool will add the [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag to all buffers that use [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), and will add [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) to all buffers used as storage for an acceleration structure where `deviceAddress` is not zero. This also means that the tool will need to add [VK\_MEMORY\_ALLOCATE\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) to memory allocations to allow the flag to be set where the application may not have otherwise required it. During capture the tool will save the queried opaque device addresses in the trace. During replay, the buffers will be created specifying the original address so any address values stored in the trace data will remain valid.
>
> Implementations are expected to separate such buffers in the GPU address space so normal allocations will avoid using these addresses. Applications and tools should avoid mixing application-provided and implementation-provided addresses for buffers created with [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), to avoid address space allocation conflicts.

Applications **should** create an acceleration structure with a specific [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) other than [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

> [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is intended to be used by API translation layers. This can be used at acceleration structure creation time in cases where the actual acceleration structure type (top, mid-level, or bottom) is not yet known. The actual acceleration structure type is determined when the acceleration structure is constructed as [VK\_ACCELERATION\_STRUCTURE\_TYPE\_MID\_LEVEL\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), [VK\_ACCELERATION\_STRUCTURE\_TYPE\_TOP\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) or [VK\_ACCELERATION\_STRUCTURE\_TYPE\_BOTTOM\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html). For acceleration structures constructed by build commands, this type is specified by the build parameters. For acceleration structures constructed by acceleration structure copy commands, this type is determined by the source acceleration structure or serialized data, depending on the copy command.

If the acceleration structure will be the target of a build operation, the required size for an acceleration structure **can** be queried with [vkGetAccelerationStructureBuildSizesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureBuildSizesKHR.html). If the acceleration structure is going to be the target of a compacting copy, [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) or [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) **can** be used to obtain the compacted size required.

If the acceleration structure will be the target of a build operation with [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) it **must** include [VK\_ACCELERATION\_STRUCTURE\_CREATE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) in `createFlags` and include [VkAccelerationStructureMotionInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInfoNV.html) as an extension structure in `pNext` with the number of instances as metadata for the object.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html#_description)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagsKHR.html), [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureKHR.html)
