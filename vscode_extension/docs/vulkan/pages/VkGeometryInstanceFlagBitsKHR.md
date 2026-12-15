[**VkGeometryInstanceFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsKHR.html) — Instance flag bits

Possible values of `flags` in the instance modifying the behavior of that instance are:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkGeometryInstanceFlagBitsKHR {
    VK_GEOMETRY_INSTANCE_TRIANGLE_FACING_CULL_DISABLE_BIT_KHR = 0x00000001,
    VK_GEOMETRY_INSTANCE_TRIANGLE_FLIP_FACING_BIT_KHR = 0x00000002,
    VK_GEOMETRY_INSTANCE_FORCE_OPAQUE_BIT_KHR = 0x00000004,
    VK_GEOMETRY_INSTANCE_FORCE_NO_OPAQUE_BIT_KHR = 0x00000008,
  // Provided by VK_KHR_opacity_micromap
    VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_BIT_KHR = 0x00000010,
  // Provided by VK_KHR_opacity_micromap
    VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_BIT_KHR = 0x00000020,
    VK_GEOMETRY_INSTANCE_TRIANGLE_FRONT_COUNTERCLOCKWISE_BIT_KHR = VK_GEOMETRY_INSTANCE_TRIANGLE_FLIP_FACING_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_INSTANCE_TRIANGLE_CULL_DISABLE_BIT_NV = VK_GEOMETRY_INSTANCE_TRIANGLE_FACING_CULL_DISABLE_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_INSTANCE_TRIANGLE_FRONT_COUNTERCLOCKWISE_BIT_NV = VK_GEOMETRY_INSTANCE_TRIANGLE_FRONT_COUNTERCLOCKWISE_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_INSTANCE_FORCE_OPAQUE_BIT_NV = VK_GEOMETRY_INSTANCE_FORCE_OPAQUE_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_GEOMETRY_INSTANCE_FORCE_NO_OPAQUE_BIT_NV = VK_GEOMETRY_INSTANCE_FORCE_NO_OPAQUE_BIT_KHR,
  // Provided by VK_EXT_opacity_micromap
    VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_BIT_EXT = VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_BIT_KHR,
  // Provided by VK_EXT_opacity_micromap
  // VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_EXT is a legacy alias
    VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_EXT = VK_GEOMETRY_INSTANCE_FORCE_OPACITY_MICROMAP_2_STATE_BIT_EXT,
  // Provided by VK_EXT_opacity_micromap
    VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_BIT_EXT = VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_BIT_KHR,
  // Provided by VK_EXT_opacity_micromap
  // VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_EXT is a legacy alias
    VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_EXT = VK_GEOMETRY_INSTANCE_DISABLE_OPACITY_MICROMAPS_BIT_EXT,
} VkGeometryInstanceFlagBitsKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkGeometryInstanceFlagBitsKHR
typedef VkGeometryInstanceFlagBitsKHR VkGeometryInstanceFlagBitsNV;
```

## Description

- [VK\_GEOMETRY\_INSTANCE\_TRIANGLE\_FACING\_CULL\_DISABLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) disables face culling for this instance.
- [VK\_GEOMETRY\_INSTANCE\_TRIANGLE\_FLIP\_FACING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) specifies that the [facing determination](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-traversal-culling-face) for geometry in this instance is inverted. Because the facing is determined in object space, an instance transform does not change the winding, but a geometry transform does.
- [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) causes this instance to act as though [VK\_GEOMETRY\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) were specified on all geometries referenced by this instance. This behavior **can** be overridden by the SPIR-V `NoOpaqueKHR` ray flag.
- [VK\_GEOMETRY\_INSTANCE\_FORCE\_NO\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) causes this instance to act as though [VK\_GEOMETRY\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsNV.html) were not specified on all geometries referenced by this instance. This behavior **can** be overridden by the SPIR-V `OpaqueKHR` ray flag.
- [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPACITY\_MICROMAP\_2\_STATE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) forces the micromap format to 2 state mode as described in [traversal](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).
- [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) disables any opacity micromaps referenced by acceleration structures referenced by this instance as described in [traversal](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

[VK\_GEOMETRY\_INSTANCE\_FORCE\_NO\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) and [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPAQUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html) **must** not be used in the same flag.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkGeometryInstanceFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagsKHR.html)
