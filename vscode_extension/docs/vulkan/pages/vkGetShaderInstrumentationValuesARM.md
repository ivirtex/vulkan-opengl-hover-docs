[**vkGetShaderInstrumentationValuesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderInstrumentationValuesARM.html) — Retrieve shader instrumentation data

Data **can** be retrieved from an instrumentation object in units of metric blocks. The size of each metric block in bytes is `sizeof`([VkShaderInstrumentationMetricDataHeaderARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationMetricDataHeaderARM.html)) + `sizeof`(uint64\_t) × `VkPhysicalDeviceShaderInstrumentationPropertiesARM`::`numMetrics`.

To retrieve metric blocks from an instrumentation object, call:

```c
// Provided by VK_ARM_shader_instrumentation
VkResult vkGetShaderInstrumentationValuesARM(
    VkDevice device,
    VkShaderInstrumentationARM instrumentation,
    uint32_t* pMetricBlockCount,
    void* pMetricValues,
    VkShaderInstrumentationValuesFlagsARM flags);
```

## Parameters

- `device` is the logical device that was used to capture shader instrumentation data.
- `instrumentation` is the shader instrumentation object to retrieve values from.
- `pMetricBlockCount` is a pointer to an integer related to the number of metric blocks available or queried.
- `pMetricValues` is either `NULL` or a pointer to an application-allocated buffer where the results will be written.
- `flags` is reserved for future use.

## Description

If `pMetricValues` is `NULL`, then the number of metric blocks available is returned in `pMetricBlockCount`. Otherwise, `pMetricBlockCount` **must** point to a variable set by the application to the number of elements in the `pMetricValues` array, and on return the variable is overwritten with the number of metric blocks actually written to `pMetricValues`. If `pMetricBlockCount` is less than the number of metric blocks available, at most `pMetricBlockCount` elements will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available metric blocks were returned.

Metrics are written to `pMetricValues` as a tightly packed array of metric blocks, where each block consists of a `VkShaderInstrumentationMetricDataHeaderARM` header followed by `VkPhysicalDeviceShaderInstrumentationPropertiesARM`::`numMetrics` unsigned 64-bit values. The order of the metrics matches the order in which they are enumerated by [vkEnumeratePhysicalDeviceShaderInstrumentationMetricsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceShaderInstrumentationMetricsARM.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html), [VkShaderInstrumentationValuesFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationValuesFlagsARM.html)
