[**VkCopyAccelerationStructureModeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html) — Acceleration structure copy mode

Possible values of `mode` specifying additional operations to perform during the copy, are:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkCopyAccelerationStructureModeKHR {
    VK_COPY_ACCELERATION_STRUCTURE_MODE_CLONE_KHR = 0,
    VK_COPY_ACCELERATION_STRUCTURE_MODE_COMPACT_KHR = 1,
  // Provided by VK_KHR_acceleration_structure
    VK_COPY_ACCELERATION_STRUCTURE_MODE_SERIALIZE_KHR = 2,
  // Provided by VK_KHR_acceleration_structure
    VK_COPY_ACCELERATION_STRUCTURE_MODE_DESERIALIZE_KHR = 3,
  // Provided by VK_NV_ray_tracing
    VK_COPY_ACCELERATION_STRUCTURE_MODE_CLONE_NV = VK_COPY_ACCELERATION_STRUCTURE_MODE_CLONE_KHR,
  // Provided by VK_NV_ray_tracing
    VK_COPY_ACCELERATION_STRUCTURE_MODE_COMPACT_NV = VK_COPY_ACCELERATION_STRUCTURE_MODE_COMPACT_KHR,
} VkCopyAccelerationStructureModeKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkCopyAccelerationStructureModeKHR
typedef VkCopyAccelerationStructureModeKHR VkCopyAccelerationStructureModeNV;
```

## Description

- [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) creates a direct copy of the acceleration structure specified in `src` into the one specified by `dst`. The `dst` acceleration structure **must** have been created with the same parameters as `src` with the exception of `size`, which **must** be at least as large as the queried [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) size . If `src` contains references to other acceleration structures, `dst` will reference the same acceleration structures.
- [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) creates a more compact version of an acceleration structure `src` into `dst`. The acceleration structure `dst` **must** have been created with a size at least as large as that returned by [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html) , [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html), or [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) after the build of the acceleration structure specified by `src`. If `src` contains references to other acceleration structures, `dst` will reference the same acceleration structures.
- [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_SERIALIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) serializes the acceleration structure to a semi-opaque format which can be reloaded on a compatible implementation.
- [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_DESERIALIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) deserializes the semi-opaque serialization format in the buffer to the acceleration structure. After deserialization, the destination acceleration structure is treated as having the same acceleration structure type as the originally serialized acceleration structure.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkCopyAccelerationStructureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureInfoKHR.html), [VkCopyAccelerationStructureToMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureToMemoryInfoKHR.html), [VkCopyMemoryToAccelerationStructureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToAccelerationStructureInfoKHR.html), [vkCmdCopyAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureNV.html)
