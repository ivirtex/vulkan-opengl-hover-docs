[**VkPerformanceValueDataINTEL**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueDataINTEL.html) — Values returned for the parameters

The `VkPerformanceValueDataINTEL` union is defined as:

```c
// Provided by VK_INTEL_performance_query
typedef union VkPerformanceValueDataINTEL {
    uint32_t value32;
    uint64_t value64;
    float valueFloat;
    VkBool32 valueBool;
    const char* valueString;
} VkPerformanceValueDataINTEL;
```

## Members

- `value32` represents 32-bit integer data.
- `value64` represents 64-bit integer data.
- `valueFloat` represents floating-point data.
- `valueBool` represents [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) data.
- `valueString` represents a pointer to a null-terminated UTF-8 string.

## Description

The correct member of the union is determined by the associated [VkPerformanceValueTypeINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueTypeINTEL.html) value.

## See Also

[VK\_INTEL\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_INTEL_performance_query.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkPerformanceValueINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceValueINTEL.html)
