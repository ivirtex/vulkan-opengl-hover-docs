[**VK_NV_ray_tracing_motion_blur**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_motion_blur.html) — device extension

## Description

Ray tracing support in the API provides an efficient mechanism to intersect rays against static geometry, but rendering algorithms often want to support motion, which is more efficiently supported with motion-specific algorithms. This extension adds a set of mechanisms to support fast tracing of moving geometry:

- A ray pipeline trace call which takes a time parameter
- Flags to enable motion support in an acceleration structure
- Support for time-varying vertex positions in a geometry
- Motion instances to move existing instances over time

The motion represented here is parameterized across a normalized timestep between 0.0 and 1.0. A motion trace using `OpTraceRayMotionNV` provides a time within that normalized range to be used when intersecting that ray with geometry. The geometry can be provided with motion by a combination of adding a second vertex position for time of 1.0 using `VkAccelerationStructureGeometryMotionTrianglesDataNV` and providing multiple transforms in the instance using `VkAccelerationStructureMotionInstanceNV`.

## New Structures

- [VkAccelerationStructureMatrixMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMatrixMotionInstanceNV.html)
- [VkAccelerationStructureMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceNV.html)
- [VkAccelerationStructureSRTMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureSRTMotionInstanceNV.html)
- [VkSRTDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSRTDataNV.html)
- Extending [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html):

  - [VkAccelerationStructureMotionInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInfoNV.html)
- Extending [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html):

  - [VkAccelerationStructureGeometryMotionTrianglesDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMotionTrianglesDataNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRayTracingMotionBlurFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingMotionBlurFeaturesNV.html)

## New Unions

- [VkAccelerationStructureMotionInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceDataNV.html)

## New Enums

- [VkAccelerationStructureMotionInstanceTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html)

## New Bitmasks

- [VkAccelerationStructureMotionInfoFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInfoFlagsNV.html)
- [VkAccelerationStructureMotionInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceFlagsNV.html)

## New Enum Constants

- `VK_NV_RAY_TRACING_MOTION_BLUR_EXTENSION_NAME`
- `VK_NV_RAY_TRACING_MOTION_BLUR_SPEC_VERSION`
- Extending [VkAccelerationStructureCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html):

  - [VK\_ACCELERATION\_STRUCTURE\_CREATE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html)
- Extending [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html):

  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_RAY\_TRACING\_ALLOW\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_GEOMETRY\_MOTION\_TRIANGLES\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_MOTION\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RAY\_TRACING\_MOTION\_BLUR\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
