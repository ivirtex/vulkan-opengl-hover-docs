[**VkDisplacementMicromapFormatNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplacementMicromapFormatNV.html) — Format enum for displacement micromaps

Formats which **can** be set in [VkMicromapUsageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageEXT.html)::`format` and [VkMicromapTriangleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTriangleKHR.html)::`format` for micromap builds, are:

```c
// Provided by VK_NV_displacement_micromap
typedef enum VkDisplacementMicromapFormatNV {
    VK_DISPLACEMENT_MICROMAP_FORMAT_64_TRIANGLES_64_BYTES_NV = 1,
    VK_DISPLACEMENT_MICROMAP_FORMAT_256_TRIANGLES_128_BYTES_NV = 2,
    VK_DISPLACEMENT_MICROMAP_FORMAT_1024_TRIANGLES_128_BYTES_NV = 3,
} VkDisplacementMicromapFormatNV;
```

## Description

- [VK\_DISPLACEMENT\_MICROMAP\_FORMAT\_64\_TRIANGLES\_64\_BYTES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplacementMicromapFormatNV.html) specifies that the given micromap format encodes 64 micro-triangles worth of displacements in 64 bytes as described in [Displacement Micromap Encoding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#displacement-micromap-encoding).
- [VK\_DISPLACEMENT\_MICROMAP\_FORMAT\_256\_TRIANGLES\_128\_BYTES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplacementMicromapFormatNV.html) specifies that the given micromap format encodes 256 micro-triangles worth of displacements in 128 bytes as described in [Displacement Micromap Encoding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#displacement-micromap-encoding).
- [VK\_DISPLACEMENT\_MICROMAP\_FORMAT\_1024\_TRIANGLES\_128\_BYTES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplacementMicromapFormatNV.html) specifies that the given micromap format encodes 1024 micro-triangles worth of displacements in 128 bytes as described in [Displacement Micromap Encoding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#displacement-micromap-encoding).

> For compactness, these values are stored as 16-bit in some structures.

## See Also

[VK\_NV\_displacement\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_displacement_micromap.html)
