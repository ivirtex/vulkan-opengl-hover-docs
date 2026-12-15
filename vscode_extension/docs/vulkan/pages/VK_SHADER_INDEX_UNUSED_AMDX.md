[**VK_SHADER_INDEX_UNUSED_AMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_INDEX_UNUSED_AMDX.html) — Sentinel for an unused shader index

[VK\_SHADER\_INDEX\_UNUSED\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_INDEX_UNUSED_AMDX.html) is a special shader index used to indicate that the created node does not override the index. In this case, the shader index is determined through other means. It is defined as:

```c
#define VK_SHADER_INDEX_UNUSED_AMDX (~0U)
```

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html)
