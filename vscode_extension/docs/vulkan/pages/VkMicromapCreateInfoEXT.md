[**VkMicromapCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html) — Structure specifying the parameters of a newly created micromap object

The `VkMicromapCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkMicromapCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkMicromapCreateFlagsEXT createFlags;
    VkBuffer buffer;
    VkDeviceSize offset;
    VkDeviceSize size;
    VkMicromapTypeEXT type;
    VkDeviceAddress deviceAddress;
} VkMicromapCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `createFlags` is a bitmask of [VkMicromapCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html) specifying additional creation parameters of the micromap.
- `buffer` is the buffer on which the micromap will be stored.
- `offset` is an offset in bytes from the base address of the buffer at which the micromap will be stored, and **must** be a multiple of `256`.
- `size` is the size required for the micromap.
- `type` is a [VkMicromapTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html) value specifying the type of micromap that will be created.
- `deviceAddress` is the device address requested for the micromap if the [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromapCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapCaptureReplayEXT) feature is being used.

## Description

If `deviceAddress` is zero, no specific address is requested.

If `deviceAddress` is not zero, `deviceAddress` **must** be an address retrieved from an identically created micromap on the same implementation. The micromap **must** also be placed on an identically created `buffer` and at the same `offset`.

Applications **should** avoid creating micromaps with application-provided addresses and implementation-provided addresses in the same process, to reduce the likelihood of [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) errors.

> The expected usage for this is that a trace capture/replay tool will add the [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag and [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) to all buffers used as storage for a micromap with [VK\_MICROMAP\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html) included in `createFlags`. This also means that the tool will need to add [VK\_MEMORY\_ALLOCATE\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html) to memory allocations to allow the [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) flag to be set where the application may not have otherwise required it. During capture the tool will save the queried opaque device addresses in the trace. During replay, the buffers will be created specifying the original address so any address values stored in the trace data will remain valid.
>
> Implementations are expected to separate such buffers in the GPU address space so normal allocations will avoid using these addresses. Applications and tools should avoid mixing application-provided and implementation-provided addresses for buffers created with [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), to avoid address space allocation conflicts.

If the micromap will be the target of a build operation, the required size for a micromap **can** be queried with [vkGetMicromapBuildSizesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMicromapBuildSizesEXT.html).

### Valid Usage

- If `deviceAddress` is not zero, `createFlags` **must** include [VK\_MICROMAP\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html)
- If `createFlags` includes [VK\_MICROMAP\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html), [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromapCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapCaptureReplayEXT) **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If `createFlags` includes [VK\_MICROMAP\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html) and `device` was created with multiple physical devices, the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled
- `buffer` **must** have been created with the [VK\_BUFFER\_USAGE\_MICROMAP\_STORAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- `buffer` **must** not have been created with [VK\_BUFFER\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html)
- The sum of `offset` and `size` **must** be less than or equal to the size of `buffer`
- `offset` **must** be a multiple of `256` bytes

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMicromapCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagsEXT.html), [VkMicromapTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMicromapEXT.html)
