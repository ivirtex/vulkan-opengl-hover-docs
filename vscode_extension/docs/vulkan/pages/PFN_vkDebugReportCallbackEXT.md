[**PFN_vkDebugReportCallbackEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDebugReportCallbackEXT.html) — Application-defined debug report callback function

The prototype for the [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html)::`pfnCallback` function implemented by the application is:

```c
// Provided by VK_EXT_debug_report
typedef VkBool32 (*PFN_vkDebugReportCallbackEXT)(
    VkDebugReportFlagsEXT flags,
    VkDebugReportObjectTypeEXT objectType,
    uint64_t object,
    size_t location,
    int32_t messageCode,
    const char* pLayerPrefix,
    const char* pMessage,
    void* pUserData);
```

## Parameters

- `flags` specifies the [VkDebugReportFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) that triggered this callback.
- `objectType` is a [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html) value specifying the type of object being used or created at the time the event was triggered.
- `object` is the object where the issue was detected. If `objectType` is [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_UNKNOWN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html), `object` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
- `location` is a component (layer, driver, loader) defined value specifying the *location* of the trigger. This is an **optional** value.
- `messageCode` is a layer-defined value indicating what test triggered this callback.
- `pLayerPrefix` is a null-terminated UTF-8 string that is an abbreviation of the name of the component making the callback. `pLayerPrefix` is only valid for the duration of the callback.
- `pMessage` is a null-terminated UTF-8 string detailing the trigger conditions. `pMessage` is only valid for the duration of the callback.
- `pUserData` is the application-defined user data pointer, equal to the value of [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html)::`pUserData` specified when the [VkDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackEXT.html) object was created.

## Description

The callback **must** not call `vkDestroyDebugReportCallbackEXT`.

The callback returns a [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), which is interpreted in a layer-specified manner. The application **should** always return [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html). The [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) value is reserved for use in layer development.

`object` **must** be a Vulkan object or [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). If `objectType` is not [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_UNKNOWN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html) and `object` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), `object` **must** be a Vulkan object of the corresponding type associated with `objectType` as defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debug-report-object-types](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debug-report-object-types).

## See Also

[VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html), [VkDebugReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagsEXT.html), [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
