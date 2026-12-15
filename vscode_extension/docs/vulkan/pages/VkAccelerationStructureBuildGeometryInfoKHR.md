[**VkAccelerationStructureBuildGeometryInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html) — Structure specifying the geometry data used to build an acceleration structure

The `VkAccelerationStructureBuildGeometryInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureBuildGeometryInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkAccelerationStructureTypeKHR type;
    VkBuildAccelerationStructureFlagsKHR flags;
    VkBuildAccelerationStructureModeKHR mode;
    VkAccelerationStructureKHR srcAccelerationStructure;
    VkAccelerationStructureKHR dstAccelerationStructure;
    uint32_t geometryCount;
    const VkAccelerationStructureGeometryKHR* pGeometries;
    const VkAccelerationStructureGeometryKHR* const* ppGeometries;
    VkDeviceOrHostAddressKHR scratchData;
} VkAccelerationStructureBuildGeometryInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is a [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) value specifying the type of acceleration structure being built.
- `flags` is a bitmask of [VkBuildAccelerationStructureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsKHR.html) specifying additional parameters of the acceleration structure.
- `mode` is a [VkBuildAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html) value specifying the type of operation to perform.
- `srcAccelerationStructure` is a pointer to an existing acceleration structure that is to be used to update the `dstAccelerationStructure` acceleration structure when `mode` is [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MODE\_UPDATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html).
- `dstAccelerationStructure` is a pointer to the target acceleration structure for the build.
- `geometryCount` specifies the number of geometries that will be built into `dstAccelerationStructure`.
- `pGeometries` is a pointer to an array of [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) structures.
- `ppGeometries` is a pointer to an array of pointers to [VkAccelerationStructureGeometryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) structures.
- `scratchData` is the device or host address of memory that will be used as scratch memory for the build.

## Description

Only one of `pGeometries` or `ppGeometries` **can** be a valid pointer, the other **must** be `NULL`. Each element of the non-`NULL` array describes the data used to build each acceleration structure geometry.

For bottom-level acceleration structures, the index of each element of the `pGeometries` or `ppGeometries` members of [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html) is used as the *geometry index* during ray traversal. The geometry index is available in ray shaders via the [`RayGeometryIndexKHR` built-in](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-raygeometryindex), and is [used to determine hit and intersection shaders executed during traversal](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shader-binding-table-hit-shader-indexing). The geometry index is available to ray queries via the `OpRayQueryGetIntersectionGeometryIndexKHR` instruction.

Setting [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) in `flags` indicates that this build is a motion top level acceleration structure. A motion top level uses instances of format [VkAccelerationStructureMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceNV.html) if [VkAccelerationStructureGeometryInstancesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryInstancesDataKHR.html)::`arrayOfPointers` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

If [VkAccelerationStructureGeometryInstancesDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryInstancesDataKHR.html)::`arrayOfPointers` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the pointer for each element of the array of instance pointers consists of 4 bits of [VkAccelerationStructureMotionInstanceTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMotionInstanceTypeNV.html) in the low 4 bits of the pointer identifying the type of structure at the pointer. The device address accessed is the value in the array with the low 4 bits set to zero. The structure at the pointer is one of [VkAccelerationStructureInstanceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceKHR.html), [VkAccelerationStructureMatrixMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMatrixMotionInstanceNV.html) or [VkAccelerationStructureSRTMotionInstanceNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureSRTMotionInstanceNV.html), depending on the type value encoded in the low 4 bits.

A top level acceleration structure with either motion instances or vertex motion in its instances **must** set [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) in `flags`.

Members `srcAccelerationStructure` and `dstAccelerationStructure` **may** be the same or different for an update operation (when `mode` is [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MODE\_UPDATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html)). If they are the same, the update happens in-place. Otherwise, the target acceleration structure is updated and the source is not modified.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html#_description)
