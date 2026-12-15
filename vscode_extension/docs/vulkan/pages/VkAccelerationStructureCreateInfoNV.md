[**VkAccelerationStructureCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoNV.html) — Structure specifying the parameters of a newly created acceleration structure object

The `VkAccelerationStructureCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkAccelerationStructureCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkDeviceSize compactedSize;
    VkAccelerationStructureInfoNV info;
} VkAccelerationStructureCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `compactedSize` is the size from the result of [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html) if this acceleration structure is going to be the target of a compacting copy.
- `info` is the [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html) structure specifying further parameters of the created acceleration structure.

### Valid Usage

- If `compactedSize` is not `0` then both `info.geometryCount` and `info.instanceCount` **must** be `0`

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureNV.html)
