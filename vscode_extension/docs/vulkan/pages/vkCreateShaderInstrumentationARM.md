[**vkCreateShaderInstrumentationARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderInstrumentationARM.html) — Create a new shader instrumentation object

To create a shader instrumentation object, call:

```c
// Provided by VK_ARM_shader_instrumentation
VkResult vkCreateShaderInstrumentationARM(
    VkDevice device,
    const VkShaderInstrumentationCreateInfoARM* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkShaderInstrumentationARM* pInstrumentation);
```

## Parameters

- `device` is the logical device that creates the shader instrumentation object.
- `pCreateInfo` is a pointer to a [VkShaderInstrumentationCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationCreateInfoARM.html) structure containing information about how the shader instrumentation object is to be created.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pInstrumentation` is a pointer to a handle in which the resulting shader instrumentation object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html), [VkShaderInstrumentationCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationCreateInfoARM.html)
