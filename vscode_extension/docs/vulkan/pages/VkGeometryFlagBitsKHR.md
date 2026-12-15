[**VkGeometryFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsKHR.html) — Bitmask specifying additional parameters for a geometry

Bits specifying additional parameters for geometries in acceleration structure builds, are:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkGeometryFlagBitsKHR {
    VK_GEOMETRY_OPAQUE_BIT_KHR = 0x00000001,
    VK_GEOMETRY_NO_DUPLICATE_ANY_HIT_INVOCATION_BIT_KHR = 0x00000002,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_OPAQUE_BIT_NV = VK_GEOMETRY_OPAQUE_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_NO_DUPLICATE_ANY_HIT_INVOCATION_BIT_NV = VK_GEOMETRY_NO_DUPLICATE_ANY_HIT_INVOCATION_BIT_KHR,
} VkGeometryFlagBitsKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkGeometryFlagBitsKHR
typedef VkGeometryFlagBitsKHR VkGeometryFlagBitsNV;
```

## Description

- [VK\_GEOMETRY\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) specifies that this geometry does not invoke the any-hit shaders even if present in a hit group.
- [VK\_GEOMETRY\_NO\_DUPLICATE\_ANY\_HIT\_INVOCATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) specifies that the implementation **must** only call the any-hit shader a single time for each primitive in this geometry. If this bit is absent an implementation **may** invoke the any-hit shader more than once for this geometry.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkGeometryFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagsKHR.html)
