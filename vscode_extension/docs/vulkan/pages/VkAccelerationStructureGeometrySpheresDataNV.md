[**VkAccelerationStructureGeometrySpheresDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometrySpheresDataNV.html) — Structure specifying a sphere geometry in a bottom-level acceleration structure

If `VkAccelerationStructureGeometrySpheresDataNV` is included in the `pNext` chain of a [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) structure, then that structure defines the sphere’s geometry data.

The `VkAccelerationStructureGeometrySpheresDataNV` structure is defined as:

```c
// Provided by VK_NV_ray_tracing_linear_swept_spheres
typedef struct VkAccelerationStructureGeometrySpheresDataNV {
    VkStructureType sType;
    const void* pNext;
    VkFormat vertexFormat;
    VkDeviceOrHostAddressConstKHR vertexData;
    VkDeviceSize vertexStride;
    VkFormat radiusFormat;
    VkDeviceOrHostAddressConstKHR radiusData;
    VkDeviceSize radiusStride;
    VkIndexType indexType;
    VkDeviceOrHostAddressConstKHR indexData;
    VkDeviceSize indexStride;
} VkAccelerationStructureGeometrySpheresDataNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of each sphere’s vertex element.
- `vertexData` is a device or host address of memory containing vertex data in form of pairs of centers of spheres that define all sphere geometry.
- `vertexStride` is the stride in bytes between each vertex element.
- `radiusFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of each sphere’s radius.
- `radiusData` is a device or host address of memory containing sphere’s radius data value.
- `radiusStride` is the stride in bytes between each radius value.
- `indexType` is the [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) of each index element.
- `indexData` is a device or host address of memory containing index data for vertex and radius buffers for this geometry. When `indexType` is [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) it **must** be `NULL`.
- `indexStride` is the stride in bytes between each index element.

### Valid Usage

- The [spheres](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-spheres) feature **must** be enabled
- `vertexStride` **must** be a multiple of:

  - the [size of the format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats) specified in `vertexFormat` if that format is a [packed format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-packed)
  - the smallest [component size](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats) specified in `vertexFormat` if that format is not a [packed format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-packed)
- `vertexStride` and `radiusStride` **must** be less than or equal to 232-1
- The [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-view-format-features) of `vertexFormat` **must** contain [VK\_FORMAT\_FEATURE\_ACCELERATION\_STRUCTURE\_VERTEX\_BUFFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- The [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-view-format-features) of `radiusFormat` **must** contain [VK\_FORMAT\_FEATURE\_2\_ACCELERATION\_STRUCTURE\_RADIUS\_BUFFER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- All values referenced in `radiusData` **must** be greater than or equal to `0`
- `indexType` **must** be [VK\_INDEX\_TYPE\_UINT16](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VK\_INDEX\_TYPE\_UINT32](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), or [VK\_INDEX\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)

## See Also

[VK\_NV\_ray\_tracing\_linear\_swept\_spheres](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_linear_swept_spheres.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
