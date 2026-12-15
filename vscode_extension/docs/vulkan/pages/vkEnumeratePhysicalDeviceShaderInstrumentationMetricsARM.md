[**vkEnumeratePhysicalDeviceShaderInstrumentationMetricsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceShaderInstrumentationMetricsARM.html) — Returns properties describing what shader instrumentation metrics are supported

To enumerate the available shader instrumentation metrics, call:

```c
// Provided by VK_ARM_shader_instrumentation
VkResult vkEnumeratePhysicalDeviceShaderInstrumentationMetricsARM(
    VkPhysicalDevice physicalDevice,
    uint32_t* pDescriptionCount,
    VkShaderInstrumentationMetricDescriptionARM* pDescriptions);
```

## Parameters

- `physicalDevice` is the physical device.
- `pDescriptionCount` is a pointer to an integer related to the number of shader instrumentation metrics available or queried.
- `pDescriptions` is either `NULL` or a pointer to an array of [VkShaderInstrumentationMetricDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationMetricDescriptionARM.html) structures.

## Description

If `pDescriptions` is `NULL`, then the number of shader instrumentation metrics available is returned in `pDescriptionCount`. Otherwise, `pDescriptionCount` **must** point to a variable set by the application to the number of elements in the `pDescriptions` array, and on return the variable is overwritten with the number of structures actually written to `pDescriptions`. If `pDescriptionCount` is less than the number of shader instrumentation metrics available, at most `pDescriptionCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available shader instrumentation metrics were returned.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkShaderInstrumentationMetricDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationMetricDescriptionARM.html)
