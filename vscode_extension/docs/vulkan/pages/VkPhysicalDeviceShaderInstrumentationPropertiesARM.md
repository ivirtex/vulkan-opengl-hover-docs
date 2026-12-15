[**VkPhysicalDeviceShaderInstrumentationPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderInstrumentationPropertiesARM.html) — Structure describing shader instrumentation properties for a physical device

The `VkPhysicalDeviceShaderInstrumentationPropertiesARM` structure is defined as:

```c
// Provided by VK_ARM_shader_instrumentation
typedef struct VkPhysicalDeviceShaderInstrumentationPropertiesARM {
    VkStructureType sType;
    void* pNext;
    uint32_t numMetrics;
    VkBool32 perBasicBlockGranularity;
} VkPhysicalDeviceShaderInstrumentationPropertiesARM;
```

## Members

The members of the `VkPhysicalDeviceShaderInstrumentationPropertiesARM` structure describe the following:

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `numMetrics` is the number of shader instrumentation metrics supported.
- `perBasicBlockGranularity` is a boolean value indicating whether shader instrumentation metrics are returned per basic block. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then all metrics for the shader are reported as basic block index `0`.

If the `VkPhysicalDeviceShaderInstrumentationPropertiesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
