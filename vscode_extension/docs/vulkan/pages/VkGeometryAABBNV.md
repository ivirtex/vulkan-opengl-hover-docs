[**VkGeometryAABBNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryAABBNV.html) — Structure specifying axis-aligned bounding box geometry in a bottom-level acceleration structure

The `VkGeometryAABBNV` structure specifies axis-aligned bounding box geometry in a bottom-level acceleration structure, and is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkGeometryAABBNV {
    VkStructureType sType;
    const void* pNext;
    VkBuffer aabbData;
    uint32_t numAABBs;
    uint32_t stride;
    VkDeviceSize offset;
} VkGeometryAABBNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `aabbData` is the buffer containing axis-aligned bounding box data.
- `numAABBs` is the number of AABBs in this geometry.
- `stride` is the stride in bytes between AABBs in `aabbData`.
- `offset` is the offset in bytes of the first AABB in `aabbData`.

## Description

The AABB data in memory is six 32-bit floats consisting of the minimum x, y, and z values followed by the maximum x, y, and z values.

### Valid Usage

- `offset` **must** be less than the size of `aabbData`
- `offset` **must** be a multiple of `8`
- `stride` **must** be a multiple of `8`

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkGeometryDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryDataNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
