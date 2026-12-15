[**VkToolPurposeFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html) — Bitmask specifying the purposes of an active tool

Bits which **can** be set in [VkPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceToolProperties.html)::`purposes`, specifying the purposes of an active tool, are:

```c
// Provided by VK_VERSION_1_3
typedef enum VkToolPurposeFlagBits {
    VK_TOOL_PURPOSE_VALIDATION_BIT = 0x00000001,
    VK_TOOL_PURPOSE_PROFILING_BIT = 0x00000002,
    VK_TOOL_PURPOSE_TRACING_BIT = 0x00000004,
    VK_TOOL_PURPOSE_ADDITIONAL_FEATURES_BIT = 0x00000008,
    VK_TOOL_PURPOSE_MODIFYING_FEATURES_BIT = 0x00000010,
  // Provided by VK_EXT_debug_report with VK_EXT_tooling_info, VK_EXT_debug_utils with VK_EXT_tooling_info
    VK_TOOL_PURPOSE_DEBUG_REPORTING_BIT_EXT = 0x00000020,
  // Provided by VK_EXT_debug_marker with VK_EXT_tooling_info, VK_EXT_debug_utils with VK_EXT_tooling_info
    VK_TOOL_PURPOSE_DEBUG_MARKERS_BIT_EXT = 0x00000040,
  // Provided by VK_EXT_tooling_info
    VK_TOOL_PURPOSE_VALIDATION_BIT_EXT = VK_TOOL_PURPOSE_VALIDATION_BIT,
  // Provided by VK_EXT_tooling_info
    VK_TOOL_PURPOSE_PROFILING_BIT_EXT = VK_TOOL_PURPOSE_PROFILING_BIT,
  // Provided by VK_EXT_tooling_info
    VK_TOOL_PURPOSE_TRACING_BIT_EXT = VK_TOOL_PURPOSE_TRACING_BIT,
  // Provided by VK_EXT_tooling_info
    VK_TOOL_PURPOSE_ADDITIONAL_FEATURES_BIT_EXT = VK_TOOL_PURPOSE_ADDITIONAL_FEATURES_BIT,
  // Provided by VK_EXT_tooling_info
    VK_TOOL_PURPOSE_MODIFYING_FEATURES_BIT_EXT = VK_TOOL_PURPOSE_MODIFYING_FEATURES_BIT,
} VkToolPurposeFlagBits;
```

```c
// Provided by VK_EXT_tooling_info
// Equivalent to VkToolPurposeFlagBits
typedef VkToolPurposeFlagBits VkToolPurposeFlagBitsEXT;
```

## Description

- [VK\_TOOL\_PURPOSE\_VALIDATION\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool provides validation of API usage.
- [VK\_TOOL\_PURPOSE\_PROFILING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool provides profiling of API usage.
- [VK\_TOOL\_PURPOSE\_TRACING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool is capturing data about the application’s API usage, including anything from simple logging to capturing data for later replay.
- [VK\_TOOL\_PURPOSE\_ADDITIONAL\_FEATURES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool provides additional API features/extensions on top of the underlying implementation.
- [VK\_TOOL\_PURPOSE\_MODIFYING\_FEATURES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool modifies the API features/limits/extensions presented to the application.
- [VK\_TOOL\_PURPOSE\_DEBUG\_REPORTING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool reports additional information to the application via callbacks specified by [vkCreateDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugReportCallbackEXT.html) or [vkCreateDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugUtilsMessengerEXT.html)
- [VK\_TOOL\_PURPOSE\_DEBUG\_MARKERS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBitsEXT.html) specifies that the tool consumes [debug markers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-debug-markers) or [object debug annotation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-object-debug-annotation), [queue labels](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-queue-labels), or [command buffer labels](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-command-buffer-labels)

## See Also

[VK\_EXT\_tooling\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_tooling_info.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkToolPurposeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlags.html)
