[**VK_NV_ray_tracing_linear_swept_spheres**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_linear_swept_spheres.html) — device extension

## Description

This extension adds two new primitives for ray tracing: a sphere primitive and a linear swept sphere (LSS) primitive. The purpose of the LSS primitive is to enable rendering of high quality hair and fur using a compact primitive representation encoded in the acceleration structure. Sphere primitives are defined by a position and a radius and are a subset of LSS, but are useful in their own right, for example for particle systems.

This extension adds support for the following SPIR-V extension in Vulkan:

- `SPV_NV_linear_swept_spheres`

## New Structures

- Extending [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html):

  - [VkAccelerationStructureGeometryLinearSweptSpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryLinearSweptSpheresDataNV.html)
  - [VkAccelerationStructureGeometrySpheresDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometrySpheresDataNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRayTracingLinearSweptSpheresFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingLinearSweptSpheresFeaturesNV.html)

## New Enums

- [VkRayTracingLssIndexingModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssIndexingModeNV.html)
- [VkRayTracingLssPrimitiveEndCapsModeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingLssPrimitiveEndCapsModeNV.html)

## New Enum Constants

- `VK_NV_RAY_TRACING_LINEAR_SWEPT_SPHERES_EXTENSION_NAME`
- `VK_NV_RAY_TRACING_LINEAR_SWEPT_SPHERES_SPEC_VERSION`
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_ACCELERATION\_STRUCTURE\_RADIUS\_BUFFER\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html):

  - [VK\_GEOMETRY\_TYPE\_LINEAR\_SWEPT\_SPHERES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
  - [VK\_GEOMETRY\_TYPE\_SPHERES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_ALLOW\_SPHERES\_AND\_LINEAR\_SWEPT\_SPHERES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_GEOMETRY\_LINEAR\_SWEPT\_SPHERES\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_GEOMETRY\_SPHERES\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RAY\_TRACING\_LINEAR\_SWEPT\_SPHERES\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New or Modified Built-In Variables

- [`HitIsSphereNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitissphere)
- [`HitIsLSSNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitislss)
- [`HitSpherePositionNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitsphereposition)
- [`HitSphereRadiusNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitsphereradius)
- [`HitLSSPositionsNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitlsspositions)
- [`HitLSSRadiiNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-hitlssradii)

## New SPIR-V Capabilities

- [`RayTracingSpheresGeometryNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RayTracingSpheresGeometryNV)
- [`RayTracingLinearSweptSpheresGeometryNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RayTracingLinearSweptSpheresGeometryNV)
