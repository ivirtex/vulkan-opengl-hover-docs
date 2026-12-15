[**VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT.html) — Structure describing shader module identifier properties of an implementation

The `VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_ray_tracing_invocation_reorder
typedef struct VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkRayTracingInvocationReorderModeEXT rayTracingInvocationReorderReorderingHint;
    uint32_t maxShaderBindingTableRecordIndex;
} VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rayTracingInvocationReorderReorderingHint` is a hint indicating if the implementation **may** reorder at the reorder calls.
- `maxShaderBindingTableRecordIndex` is the maximum shader binding table record index allowed to be passed in to `OpHitObjectSetShaderBindingTableRecordIndexEXT`.

## Description

If `rayTracingInvocationReorderReorderingHint` is [VK\_RAY\_TRACING\_INVOCATION\_REORDER\_MODE\_REORDER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingInvocationReorderModeNV.html) there **must** exist conditions under which the ordered set of invocations before a reorder instruction is different than the ordered set of invocations after the reorder instruction. The ordering of a set of invocations is determined by the `SubgroupId` of an invocation’s subgroup and the `SubgroupLocalInvocationId` of an invocation within that subgroup.

The reorder instructions are:

- `OpReorderThreadWithHintEXT`
- `OpReorderThreadWithHitObjectEXT`
- `OpHitObjectReorderExecuteShaderEXT`
- `OpHitObjectTraceReorderExecuteEXT`
- `OpHitObjectTraceMotionReorderExecuteEXT`

> Because the extension changes how hits are managed there is a compatibility reason to expose the extension even when an implementation does not have sorting active.

If the `VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_ray\_tracing\_invocation\_reorder](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_ray_tracing_invocation_reorder.html), [VkRayTracingInvocationReorderModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingInvocationReorderModeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
