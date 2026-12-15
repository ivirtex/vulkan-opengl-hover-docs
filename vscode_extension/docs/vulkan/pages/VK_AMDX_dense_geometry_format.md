[**VK_AMDX_dense_geometry_format**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_dense_geometry_format.html) — device extension

## Description

This extension adds the ability to build ray tracing acceleration structures from pre-compressed `Dense Geometry Format` geometry data.

## New Structures

- Extending [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html):

  - [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDenseGeometryFormatFeaturesAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDenseGeometryFormatFeaturesAMDX.html)

## New Enums

- [VkCompressedTriangleFormatAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompressedTriangleFormatAMDX.html)

## New Enum Constants

- `VK_AMDX_DENSE_GEOMETRY_FORMAT_EXTENSION_NAME`
- `VK_AMDX_DENSE_GEOMETRY_FORMAT_SPEC_VERSION`
- [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_BYTE\_ALIGNMENT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPRESSED_TRIANGLE_FORMAT_DGF1_BYTE_ALIGNMENT_AMDX.html)
- [VK\_COMPRESSED\_TRIANGLE\_FORMAT\_DGF1\_BYTE\_STRIDE\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPRESSED_TRIANGLE_FORMAT_DGF1_BYTE_STRIDE_AMDX.html)
- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_COMPRESSED\_DATA\_DGF1\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html):

  - [VK\_GEOMETRY\_TYPE\_DENSE\_GEOMETRY\_FORMAT\_TRIANGLES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_DENSE\_GEOMETRY\_FORMAT\_TRIANGLES\_DATA\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DENSE\_GEOMETRY\_FORMAT\_FEATURES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None.
