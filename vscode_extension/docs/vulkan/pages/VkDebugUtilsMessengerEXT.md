[**VkDebugUtilsMessengerEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerEXT.html) — Opaque handle to a debug messenger object

A `VkDebugUtilsMessengerEXT` is a messenger object which handles passing along debug messages to a provided debug callback.

```c
// Provided by VK_EXT_debug_utils
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkDebugUtilsMessengerEXT)
```

## Description

The debug messenger will provide detailed feedback on the application’s use of Vulkan when events of interest occur. When an event of interest does occur, the debug messenger will submit a debug message to the debug callback that was provided during its creation. Additionally, the debug messenger is responsible for filtering out debug messages that the callback is not interested in and will only provide desired debug messages.

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [vkCreateDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugUtilsMessengerEXT.html), [vkDestroyDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDebugUtilsMessengerEXT.html)
