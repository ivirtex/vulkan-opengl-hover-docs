[**VkCopyAccelerationStructureInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureInfoKHR.html) — Parameters for copying an acceleration structure

The `VkCopyAccelerationStructureInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkCopyAccelerationStructureInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkAccelerationStructureKHR src;
    VkAccelerationStructureKHR dst;
    VkCopyAccelerationStructureModeKHR mode;
} VkCopyAccelerationStructureInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `src` is the source acceleration structure for the copy.
- `dst` is the target acceleration structure for the copy.
- `mode` is a [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html) value specifying additional operations to perform during the copy.

### Valid Usage

- `mode` **must** be [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) or [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html)
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), `src` **must** have been constructed with [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_COMPACTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) in the build
- The range of `src` accessed by this command **must** be fully backed by physical memory
- The range of `dst` accessed by this command **must** be fully backed by physical memory
- The range of memory backing `dst` that is accessed by this command **must** not overlap the memory backing `src` that is accessed by this command
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), the memory pointed to by `dst` **must** be at least as large as the size of `src`, as reported by [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) or [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) with a query type of [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), the memory pointed to by `dst` **must** be at least as large as the compacted size of `src`, as reported by [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) or [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) with a query type of [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_COMPACTED\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html), [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureKHR.html), [vkCopyAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyAccelerationStructureKHR.html)
