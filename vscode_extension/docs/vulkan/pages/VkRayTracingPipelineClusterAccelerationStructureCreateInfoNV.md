[**VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV.html) — Structure controlling if cluster acceleration structures are allowed

The [VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV.html) structure is defined as:

```c
// Provided by VK_KHR_ray_tracing_pipeline with VK_NV_cluster_acceleration_structure
typedef struct VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 allowClusterAccelerationStructure;
} VkRayTracingPipelineClusterAccelerationStructureCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `allowClusterAccelerationStructure` controls if cluster acceleration structures are allowed in the ray tracing pipeline.

## Description

If no cluster acceleration structures are present in the ray tracing pipeline, `allowClusterAccelerationStructure` **should** not be used to prevent traversal penalty on some implementations.

### Valid Usage

- The [`VkPhysicalDeviceClusterAccelerationStructureFeaturesNV`::`clusterAccelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-clusterAccelerationStructure) feature **must** be enabled

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
