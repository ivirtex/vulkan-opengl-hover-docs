[**VkOpacityMicromapSpecialIndexKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexKHR.html) — Enum for special indices in the opacity micromap

The [VkOpacityMicromapSpecialIndexKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexKHR.html) enumeration is defined as:

```c
// Provided by VK_KHR_opacity_micromap
typedef enum VkOpacityMicromapSpecialIndexKHR {
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_TRANSPARENT_KHR = -1,
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_OPAQUE_KHR = -2,
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_TRANSPARENT_KHR = -3,
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_OPAQUE_KHR = -4,
  // Provided by VK_EXT_opacity_micromap with VK_NV_cluster_acceleration_structure
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_CLUSTER_GEOMETRY_DISABLE_OPACITY_MICROMAP_NV = -5,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_TRANSPARENT_EXT = VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_TRANSPARENT_KHR,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_OPAQUE_EXT = VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_OPAQUE_KHR,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_TRANSPARENT_EXT = VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_TRANSPARENT_KHR,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_OPAQUE_EXT = VK_OPACITY_MICROMAP_SPECIAL_INDEX_FULLY_UNKNOWN_OPAQUE_KHR,
} VkOpacityMicromapSpecialIndexKHR;
```

```c
// Provided by VK_EXT_opacity_micromap
// Equivalent to VkOpacityMicromapSpecialIndexKHR
typedef VkOpacityMicromapSpecialIndexKHR VkOpacityMicromapSpecialIndexEXT;
```

## Description

- [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_TRANSPARENT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) specifies that the entire triangle is fully transparent.
- [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_OPAQUE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) specifies that the entire triangle is fully opaque.
- [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_UNKNOWN\_TRANSPARENT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) specifies that the entire triangle is unknown-transparent.
- [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_UNKNOWN\_OPAQUE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) specifies that the entire triangle is unknown-opaque.
- [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_CLUSTER\_GEOMETRY\_DISABLE\_OPACITY\_MICROMAP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html) specifies that [Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap) will be disabled for this triangle and opacity value will be picked from [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html)::`baseGeometryIndexAndGeometryFlags` instead. Note that this special index is only valid for [Cluster Geometry](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#cluster-geometry).

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html)
