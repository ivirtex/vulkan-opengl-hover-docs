[**vkCmdBuildAccelerationStructuresKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html) — Build an acceleration structure

To build acceleration structures call:

```c
// Provided by VK_KHR_acceleration_structure
void vkCmdBuildAccelerationStructuresKHR(
    VkCommandBuffer commandBuffer,
    uint32_t infoCount,
    const VkAccelerationStructureBuildGeometryInfoKHR* pInfos,
    const VkAccelerationStructureBuildRangeInfoKHR* const* ppBuildRangeInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `infoCount` is the number of acceleration structures to build. It specifies the number of the `pInfos` structures and `ppBuildRangeInfos` pointers that **must** be provided.
- `pInfos` is a pointer to an array of `infoCount` [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html) structures defining the geometry used to build each acceleration structure.
- `ppBuildRangeInfos` is a pointer to an array of `infoCount` pointers to arrays of [VkAccelerationStructureBuildRangeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildRangeInfoKHR.html) structures. Each `ppBuildRangeInfos`\[i] is a pointer to an array of `pInfos`\[i].`geometryCount` [VkAccelerationStructureBuildRangeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildRangeInfoKHR.html) structures defining dynamic offsets to the addresses where geometry data is stored, as defined by `pInfos`\[i].

## Description

The `vkCmdBuildAccelerationStructuresKHR` command provides the ability to initiate multiple acceleration structure builds, however there is no ordering or synchronization implied between any of the individual acceleration structure builds.

> This means that an application **cannot** build a top-level acceleration structure in the same [vkCmdBuildAccelerationStructuresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html) call as the associated bottom-level or instance acceleration structures are being built. Similarly, the application **cannot** build a bottom-level acceleration structure in the same [vkCmdBuildAccelerationStructuresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html) call as the associated micromaps are being built. There also **cannot** be any memory aliasing between any acceleration structure memories or scratch memories being used by any of the builds.

The input buffers passed to this command will be referenced by the implementation for the duration of this command’s execution on the device.

After the command completes, the acceleration structure **may** hold a reference to any acceleration structure specified by an active instance contained therein. Apart from this referencing, acceleration structures **must** be fully self-contained. Micromaps **must** always be fully-self-contained.

The application **can** reuse or free any memory which was used by the command as an input or as scratch without affecting the results of future commands, provided proper synchronization is used as described below.

> A [VkAccelerationStructureBuildRangeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildRangeInfoKHR.html) structure is not used when building an acceleration structure with any of the following geometry types, and **must** be NULL: [**VK\_GEOMETRY\_TYPE\_DENSE\_GEOMETRY\_FORMAT\_TRIANGLES\_AMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html) [VK\_GEOMETRY\_TYPE\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html)

> The required alignment of the device addresses passed in to parameters below might not be provided by the base address of a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) created with the correct usage flags and must still be manually aligned by the application code.

Accesses to the acceleration structure scratch buffers as identified by the [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html)::`scratchData` buffer device addresses **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of ([VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) | [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)). Accesses to each [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html)::`srcAccelerationStructure` and [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html)::`dstAccelerationStructure` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) or [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), as appropriate.

Accesses to other input buffers as identified by any used values of [VkAccelerationStructureGeometryMotionTrianglesDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMotionTrianglesDataNV.html)::`vertexData`, [VkAccelerationStructureGeometryMicromapDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMicromapDataKHR.html)::`data`, [VkAccelerationStructureGeometryMicromapDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMicromapDataKHR.html)::`triangleArray`, [VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDenseGeometryFormatTrianglesDataAMDX.html)::`compressedData`, [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html)::`vertexData`, [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html)::`indexData`, [VkAccelerationStructureGeometryTrianglesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryTrianglesDataKHR.html)::`transformData`, [VkAccelerationStructureGeometryAabbsDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryAabbsDataKHR.html)::`data`, and [VkAccelerationStructureGeometryInstancesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryInstancesDataKHR.html)::`data` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_SHADER\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdBuildAccelerationStructuresKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html), [VkAccelerationStructureBuildRangeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildRangeInfoKHR.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
