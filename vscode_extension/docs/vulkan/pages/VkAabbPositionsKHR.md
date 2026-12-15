[**VkAabbPositionsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAabbPositionsKHR.html) — Structure specifying two opposing corners of an axis-aligned bounding box

The `VkAabbPositionsKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAabbPositionsKHR {
    float minX;
    float minY;
    float minZ;
    float maxX;
    float maxY;
    float maxZ;
} VkAabbPositionsKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkAabbPositionsKHR
typedef VkAabbPositionsKHR VkAabbPositionsNV;
```

## Members

- `minX` is the x position of one opposing corner of a bounding box.
- `minY` is the y position of one opposing corner of a bounding box.
- `minZ` is the z position of one opposing corner of a bounding box.
- `maxX` is the x position of the other opposing corner of a bounding box.
- `maxY` is the y position of the other opposing corner of a bounding box.
- `maxZ` is the z position of the other opposing corner of a bounding box.

### Valid Usage

- `minX` **must** be less than or equal to `maxX`
- `minY` **must** be less than or equal to `maxY`
- `minZ` **must** be less than or equal to `maxZ`

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html)
