[**VkShaderInstrumentationCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationCreateInfoARM.html) — Structure specifying parameters of a newly created shader instrumentation

The `VkShaderInstrumentationCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_shader_instrumentation
typedef struct VkShaderInstrumentationCreateInfoARM {
    VkStructureType sType;
    void* pNext;
} VkShaderInstrumentationCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderInstrumentationARM.html)
