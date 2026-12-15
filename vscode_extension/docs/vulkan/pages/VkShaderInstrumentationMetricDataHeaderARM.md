[**VkShaderInstrumentationMetricDataHeaderARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationMetricDataHeaderARM.html) — Structure describing the header of a metric block

The shader instrumentation metrics block header is defined as:

```c
// Provided by VK_ARM_shader_instrumentation
typedef struct VkShaderInstrumentationMetricDataHeaderARM {
    uint32_t resultIndex;
    uint32_t resultSubIndex;
    VkShaderStageFlags stages;
    uint32_t basicBlockIndex;
} VkShaderInstrumentationMetricDataHeaderARM;
```

## Members

- `resultIndex` is the result index of the metric block, as captured when the command was recorded.
- `resultSubIndex` is a secondary index with the result index, explained further below.
- `stages` is a bitfield of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) describing the shader stages that the metric block is for.
- `basicBlockIndex` is the index of the basic block within the shader that the metric block is for.

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html)
