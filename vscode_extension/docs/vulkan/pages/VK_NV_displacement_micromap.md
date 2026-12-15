[**VK_NV_displacement_micromap**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_displacement_micromap.html) — device extension

## Description

Ray tracing can very efficiently render from geometry which has very fine detail, but when using only a basic triangle representation, memory consumption can be an issue. This extension adds the ability to add a *displacement map* to add more detail to triangles in an acceleration structure with an efficient in-memory format. The format is externally visible to allow the application to compress its internal geometry representations into the compressed format ahead of time. This format adds displacements along a defined vector to subtriangle vertices which are subdivided from the main triangles.

This extension provides:

- a new [VkMicromapTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html) format for the displacement micromap,
- a structure to extend [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html) to attach a displacement micromap to the geometry of the acceleration structure,
- enums extending [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html) to allow for updates.

## New Structures

- Extending [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html):

  - [VkAccelerationStructureTrianglesDisplacementMicromapNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTrianglesDisplacementMicromapNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDisplacementMicromapFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDisplacementMicromapFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDisplacementMicromapPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDisplacementMicromapPropertiesNV.html)

## New Enums

- [VkDisplacementMicromapFormatNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplacementMicromapFormatNV.html)

## New Enum Constants

- `VK_NV_DISPLACEMENT_MICROMAP_EXTENSION_NAME`
- `VK_NV_DISPLACEMENT_MICROMAP_SPEC_VERSION`
- Extending [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html):

  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_DISPLACEMENT\_MICROMAP\_UPDATE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_DISPLACEMENT\_MICROMAP\_UPDATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- Extending [VkMicromapTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html):

  - [VK\_MICROMAP\_TYPE\_DISPLACEMENT\_MICROMAP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_RAY\_TRACING\_DISPLACEMENT\_MICROMAP\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_TRIANGLES\_DISPLACEMENT\_MICROMAP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DISPLACEMENT\_MICROMAP\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DISPLACEMENT\_MICROMAP\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
