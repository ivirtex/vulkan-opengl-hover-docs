[**vkClearShaderInstrumentationMetricsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkClearShaderInstrumentationMetricsARM.html) — Clear shader instrumentation metrics to zero

To clear the value of all metric blocks in an instrumentation object to zero, call:

```c
// Provided by VK_ARM_shader_instrumentation
void vkClearShaderInstrumentationMetricsARM(
    VkDevice device,
    VkShaderInstrumentationARM instrumentation);
```

## Parameters

- `device` is the logical device that owns the shader instrumentation object.
- `instrumentation` is the shader instrumentation object to clear.

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html)
