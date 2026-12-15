[**VK_EXT_opacity_micromap**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html) — device extension

## Description

When adding transparency to a ray traced scene, an application can choose between further tessellating the geometry or using an any-hit shader to allow the ray through specific parts of the geometry. These options have the downside of either significantly increasing memory consumption or adding runtime overhead to run shader code in the middle of traversal, respectively.

This extension adds the ability to add an *opacity micromap* to geometry when building an acceleration structure. The opacity micromap compactly encodes opacity information which can be read by the implementation to mark parts of triangles as opaque or transparent. The format is externally visible to allow the application to compress its internal geometry and surface representations into the compressed format ahead of time. The compressed format subdivides each triangle into a set of subtriangles, each of which can be assigned either two or four opacity values. These opacity values can control if a ray hitting that subtriangle is treated as an opaque hit, complete miss, or possible hit, depending on the controls described in [Ray Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

This extension provides:

- a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) structure to store the micromap,
- functions similar to acceleration structure build functions to build the opacity micromap array, and
- a structure to extend [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html) to attach a micromap to the geometry of the acceleration structure.

## New Object Types

- [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html)

## New Commands

- [vkBuildMicromapsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkBuildMicromapsEXT.html)
- [vkCmdBuildMicromapsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildMicromapsEXT.html)
- [vkCmdCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToMicromapEXT.html)
- [vkCmdCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapEXT.html)
- [vkCmdCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html)
- [vkCmdWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html)
- [vkCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToMicromapEXT.html)
- [vkCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapEXT.html)
- [vkCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapToMemoryEXT.html)
- [vkCreateMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMicromapEXT.html)
- [vkDestroyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyMicromapEXT.html)
- [vkGetDeviceMicromapCompatibilityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMicromapCompatibilityEXT.html)
- [vkGetMicromapBuildSizesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMicromapBuildSizesEXT.html)
- [vkWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteMicromapsPropertiesEXT.html)

## New Structures

- [VkCopyMemoryToMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToMicromapInfoEXT.html)
- [VkCopyMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapInfoEXT.html)
- [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html)
- [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html)
- [VkMicromapBuildSizesInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildSizesInfoEXT.html)
- [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html)
- [VkMicromapTriangleEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTriangleEXT.html)
- [VkMicromapUsageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageEXT.html)
- [VkMicromapVersionInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapVersionInfoEXT.html)
- Extending [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html), [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html):

  - [VkAccelerationStructureTrianglesOpacityMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTrianglesOpacityMicromapEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceOpacityMicromapFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceOpacityMicromapFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceOpacityMicromapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceOpacityMicromapPropertiesEXT.html)

## New Enums

- [VkBuildMicromapFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html)
- [VkBuildMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapModeEXT.html)
- [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html)
- [VkMicromapCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagBitsEXT.html)
- [VkMicromapTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html)
- [VkOpacityMicromapFormatEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html)
- [VkOpacityMicromapSpecialIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html)

## New Bitmasks

- [VkBuildMicromapFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagsEXT.html)
- [VkMicromapCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateFlagsEXT.html)

## New Enum Constants

- `VK_EXT_OPACITY_MICROMAP_EXTENSION_NAME`
- `VK_EXT_OPACITY_MICROMAP_SPEC_VERSION`
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_MICROMAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_MICROMAP\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_MICROMAP\_BUILD\_INPUT\_READ\_ONLY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
  - [VK\_BUFFER\_USAGE\_MICROMAP\_STORAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html):

  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_DISABLE\_OPACITY\_MICROMAPS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_OPACITY\_MICROMAP\_DATA\_UPDATE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_OPACITY\_MICROMAP\_DATA\_UPDATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_OPACITY\_MICROMAP\_UPDATE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
  - [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_OPACITY\_MICROMAP\_UPDATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html)
- Extending [VkGeometryInstanceFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsKHR.html):

  - [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_DISABLE\_OPACITY\_MICROMAPS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPACITY\_MICROMAP\_2\_STATE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
  - [VK\_GEOMETRY\_INSTANCE\_FORCE\_OPACITY\_MICROMAP\_2\_STATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryInstanceFlagBitsNV.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_MICROMAP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkOpacityMicromapFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatKHR.html):

  - [VK\_OPACITY\_MICROMAP\_FORMAT\_2\_STATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html)
  - [VK\_OPACITY\_MICROMAP\_FORMAT\_4\_STATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html)
- Extending [VkOpacityMicromapSpecialIndexKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexKHR.html):

  - [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_OPAQUE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html)
  - [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_TRANSPARENT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html)
  - [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_UNKNOWN\_OPAQUE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html)
  - [VK\_OPACITY\_MICROMAP\_SPECIAL\_INDEX\_FULLY\_UNKNOWN\_TRANSPARENT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapSpecialIndexEXT.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_RAY\_TRACING\_OPACITY\_MICROMAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_MICROMAP\_COMPACTED\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
  - [VK\_QUERY\_TYPE\_MICROMAP\_SERIALIZATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACCELERATION\_STRUCTURE\_TRIANGLES\_OPACITY\_MICROMAP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_MEMORY\_TO\_MICROMAP\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_MICROMAP\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_MICROMAP\_TO\_MEMORY\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MICROMAP\_BUILD\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MICROMAP\_BUILD\_SIZES\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MICROMAP\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MICROMAP\_VERSION\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_OPACITY\_MICROMAP\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_OPACITY\_MICROMAP\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html) or [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) is supported:

- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_MICROMAP\_BUILD\_INPUT\_READ\_ONLY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
  - [VK\_BUFFER\_USAGE\_2\_MICROMAP\_STORAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_OPACITY\_MICROMAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)

## Promotion to VK\_KHR\_opacity\_micromap

Functionality in this extension is included in VK\_KHR\_opacity\_micromap. The type, enum and command names are still aliases of the KHR functionality with some exceptions.

While most application-visible functionality is available through both extensions, two notable differences to be aware of are:

- The `hostMicromapCommands` feature and its associated host-side build, copy, and query commands are only exposed by [VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html); those commands are [legacy](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-host-builds) and are not included in [VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html).
- The two extensions differ in how opacity micromap data is consumed by ray query traversal. With [VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html) enabled, opacity micromap data present in the acceleration structure is always consumed. With only [VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html) enabled and its `micromap` feature enabled, opacity micromap data is consumed only when the shader declares the `OpacityMicromapIdKHR` execution mode with its specialization-constant operand equal to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). If both extensions are enabled, the [VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html) behavior applies and the execution mode is not required. Traversal initiated by [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instructions is unaffected by this difference; it requires [VK\_PIPELINE\_CREATE\_RAY\_TRACING\_OPACITY\_MICROMAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) under either extension.

See the VK\_KHR\_opacity\_micromap proposal for details on the differences.

## Reference Code

```c++
uint32_t BarycentricsToSpaceFillingCurveIndex(float u, float v, uint32_t level)
{
    u = clamp(u, 0.0f, 1.0f);
    v = clamp(v, 0.0f, 1.0f);

    uint32_t iu, iv, iw;

    // Quantize barycentric coordinates
    float fu = u * (1u << level);
    float fv = v * (1u << level);

    iu = (uint32_t)fu;
    iv = (uint32_t)fv;

    float uf = fu - float(iu);
    float vf = fv - float(iv);

    if (iu >= (1u << level)) iu = (1u << level) - 1u;
    if (iv >= (1u << level)) iv = (1u << level) - 1u;

    uint32_t iuv = iu + iv;

    if (iuv >= (1u << level))
        iu -= iuv - (1u << level) + 1u;

    iw = ~(iu + iv);

    if (uf + vf >= 1.0f && iuv < (1u << level) - 1u) --iw;

    uint32_t b0 = ~(iu ^ iw);
    b0 &= ((1u << level) - 1u);
    uint32_t t = (iu ^ iv) & b0;

    uint32_t f = t;
    f ^= f >> 1u;
    f ^= f >> 2u;
    f ^= f >> 4u;
    f ^= f >> 8u;
    uint32_t b1 = ((f ^ iu) & ~b0) | t;

    // Interleave bits
    b0 = (b0 | (b0 << 8u)) & 0x00ff00ffu;
    b0 = (b0 | (b0 << 4u)) & 0x0f0f0f0fu;
    b0 = (b0 | (b0 << 2u)) & 0x33333333u;
    b0 = (b0 | (b0 << 1u)) & 0x55555555u;
    b1 = (b1 | (b1 << 8u)) & 0x00ff00ffu;
    b1 = (b1 | (b1 << 4u)) & 0x0f0f0f0fu;
    b1 = (b1 | (b1 << 2u)) & 0x33333333u;
    b1 = (b1 | (b1 << 1u)) & 0x55555555u;

    return b0 | (b1 << 1u);
}
```
