[**vkDestroyShaderInstrumentationARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyShaderInstrumentationARM.html) — Destroy a shader instrumentation object

To destroy a shader instrumentation object, call:

```c
// Provided by VK_ARM_shader_instrumentation
void vkDestroyShaderInstrumentationARM(
    VkDevice device,
    VkShaderInstrumentationARM instrumentation,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the shader instrumentation.
- `instrumentation` is the handle of the shader instrumentation to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `instrumentation` **must** have completed execution

### Host Synchronization

- Host access to `instrumentation` **must** be externally synchronized

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html)
