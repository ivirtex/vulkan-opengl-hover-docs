[**VK_SHADER_UNUSED_KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html) — Sentinel for an unused shader index

[VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html) is a special shader index used to indicate that a ray generation, miss, or callable shader member is not used.

```c
#define VK_SHADER_UNUSED_KHR (~0U)
```

```c
#define VK_SHADER_UNUSED_NV VK_SHADER_UNUSED_KHR
```

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html)
