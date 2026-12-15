[**VkRayTracingInvocationReorderModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingInvocationReorderModeEXT.html) — Enum providing a hint on how the application may: reorder

Values which **may** be returned in the `rayTracingInvocationReorderReorderingHint` field of `VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT` or `VkPhysicalDeviceRayTracingInvocationReorderPropertiesNV` are:

```c
// Provided by VK_EXT_ray_tracing_invocation_reorder
typedef enum VkRayTracingInvocationReorderModeEXT {
    VK_RAY_TRACING_INVOCATION_REORDER_MODE_NONE_EXT = 0,
    VK_RAY_TRACING_INVOCATION_REORDER_MODE_REORDER_EXT = 1,
  // Provided by VK_NV_ray_tracing_invocation_reorder
    VK_RAY_TRACING_INVOCATION_REORDER_MODE_NONE_NV = VK_RAY_TRACING_INVOCATION_REORDER_MODE_NONE_EXT,
  // Provided by VK_NV_ray_tracing_invocation_reorder
    VK_RAY_TRACING_INVOCATION_REORDER_MODE_REORDER_NV = VK_RAY_TRACING_INVOCATION_REORDER_MODE_REORDER_EXT,
} VkRayTracingInvocationReorderModeEXT;
```

```c
// Provided by VK_NV_ray_tracing_invocation_reorder
// Equivalent to VkRayTracingInvocationReorderModeEXT
typedef VkRayTracingInvocationReorderModeEXT VkRayTracingInvocationReorderModeNV;
```

## Description

- [VK\_RAY\_TRACING\_INVOCATION\_REORDER\_MODE\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingInvocationReorderModeNV.html) specifies that the implementation does not reorder at reorder calls.
- [VK\_RAY\_TRACING\_INVOCATION\_REORDER\_MODE\_REORDER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingInvocationReorderModeNV.html) specifies that the implementation **may** reorder at reorder calls.

## See Also

[VK\_EXT\_ray\_tracing\_invocation\_reorder](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_ray_tracing_invocation_reorder.html), [VK\_NV\_ray\_tracing\_invocation\_reorder](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing_invocation_reorder.html), [VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingInvocationReorderPropertiesEXT.html), [VkPhysicalDeviceRayTracingInvocationReorderPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRayTracingInvocationReorderPropertiesNV.html)
