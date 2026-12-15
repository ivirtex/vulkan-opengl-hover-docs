[**VkAccelerationStructureGeometryMicromapDataKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMicromapDataKHR.html) — Structure specifying the data used to build a micromap

When building micromaps with [vkCmdBuildAccelerationStructuresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html), a `VkAccelerationStructureGeometryMicromapDataKHR` structure can be added to the `pNext` chain of [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) to specify the data used to build the micromap.

The `VkAccelerationStructureGeometryMicromapDataKHR` structure is defined as:

```c
// Provided by VK_KHR_opacity_micromap
typedef struct VkAccelerationStructureGeometryMicromapDataKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t usageCountsCount;
    const VkMicromapUsageKHR* pUsageCounts;
    const VkMicromapUsageKHR* const* ppUsageCounts;
    VkDeviceAddress data;
    VkDeviceAddress triangleArray;
    VkDeviceSize triangleArrayStride;
} VkAccelerationStructureGeometryMicromapDataKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `usageCountsCount` specifies the number of usage counts structures that will be used to determine the size of this micromap.
- `pUsageCounts` is a pointer to an array of [VkMicromapUsageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html) structures.
- `ppUsageCounts` is a pointer to an array of pointers to [VkMicromapUsageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html) structures.
- `data` is the device address to memory which contains the data for the micromap.
- `triangleArray` is the device address to memory containing the [VkMicromapTriangleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTriangleKHR.html) data.
- `triangleArrayStride` is the stride in bytes between each element of `triangleArray`.

## Description

Only one of `pUsageCounts` or `ppUsageCounts` **can** be a valid pointer, the other **must** be `NULL`. The elements of the non-`NULL` array describe the total counts used to build each micromap. Each element contains a `count` which is the number of micromap triangles of that `format` and `subdivisionLevel` contained in the micromap. Multiple elements with the same `format` and `subdivisionLevel` are allowed and the total count for that `format` and `subdivisionLevel` is the sum of the `count` for each element.

Each micromap triangle refers to one element in `triangleArray` which contains the `format` and `subdivisionLevel` for that particular triangle as well as a `dataOffset` in bytes which is the location relative to `data` where that triangle’s micromap data begins. The data at `triangleArray` is laid out as a 4 byte unsigned integer for the `dataOffset` followed by a 2 byte unsigned integer for the subdivision level then a 2 byte unsigned integer for the format. In practice, compilers compile [VkMicromapTriangleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTriangleKHR.html) to match this pattern.

For opacity micromaps, the data at `data` is packed as either one bit per element for [VK\_OPACITY\_MICROMAP\_FORMAT\_2\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html) or two bits per element for [VK\_OPACITY\_MICROMAP\_FORMAT\_4\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html) and is packed from LSB to MSB in each byte. The data at each index in those bytes is interpreted as discussed in [Ray Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

### Valid Usage

- Only one of `pUsageCounts` or `ppUsageCounts` **can** be a valid pointer, the other **must** be `NULL`
- The total sum of `count` from all elements of `pUsageCounts` and `ppUsageCounts` **must** be less than or equal to [`maxMicromapTriangles`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxMicromapTriangles)
- For each member of `pUsageCounts` or `ppUsageCounts`, if `format` is [VK\_OPACITY\_MICROMAP\_FORMAT\_2\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html), `subdivisionLevel` **must** be less than or equal to [`maxOpacity2StateSubdivisionLevel`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxOpacity2StateSubdivisionLevel)
- `triangleArrayStride` **must** be greater than or equal to `8` bytes
- `triangleArrayStride` **must** be a multiple of `4` bytes

## See Also

[VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMicromapUsageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
