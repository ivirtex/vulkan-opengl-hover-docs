[**VkDebugReportFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) — Bitmask specifying events which cause a debug report callback

Bits which **can** be set in [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html)::`flags`, specifying events which cause a debug report, are:

```c
// Provided by VK_EXT_debug_report
typedef enum VkDebugReportFlagBitsEXT {
    VK_DEBUG_REPORT_INFORMATION_BIT_EXT = 0x00000001,
    VK_DEBUG_REPORT_WARNING_BIT_EXT = 0x00000002,
    VK_DEBUG_REPORT_PERFORMANCE_WARNING_BIT_EXT = 0x00000004,
    VK_DEBUG_REPORT_ERROR_BIT_EXT = 0x00000008,
    VK_DEBUG_REPORT_DEBUG_BIT_EXT = 0x00000010,
} VkDebugReportFlagBitsEXT;
```

## Description

- [VK\_DEBUG\_REPORT\_ERROR\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifies that the application has violated a valid usage condition of the Specification.
- [VK\_DEBUG\_REPORT\_WARNING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifies use of Vulkan that **may** expose an application bug. Such cases may not be immediately harmful, such as a fragment shader outputting to a location with no attachment. Other cases **may** point to behavior that is almost certainly bad when unintended such as using an image whose memory has not been filled. In general if you see a warning but you know that the behavior is intended/desired, then simply ignore the warning.
- [VK\_DEBUG\_REPORT\_PERFORMANCE\_WARNING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifies a potentially non-optimal use of Vulkan, e.g. using [vkCmdClearColorImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearColorImage.html) when setting [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html)::`loadOp` to [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) would have worked.
- [VK\_DEBUG\_REPORT\_INFORMATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifies an informational message such as resource details that may be handy when debugging an application.
- [VK\_DEBUG\_REPORT\_DEBUG\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifies diagnostic information from the implementation and layers.

## See Also

[VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html), [VkDebugReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagsEXT.html)
