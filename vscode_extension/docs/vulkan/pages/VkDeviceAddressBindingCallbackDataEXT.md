[**VkDeviceAddressBindingCallbackDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingCallbackDataEXT.html) — Structure specifying parameters returned to the callback

The definition of `VkDeviceAddressBindingCallbackDataEXT` is:

```c
// Provided by VK_EXT_device_address_binding_report
typedef struct VkDeviceAddressBindingCallbackDataEXT {
    VkStructureType sType;
    void* pNext;
    VkDeviceAddressBindingFlagsEXT flags;
    VkDeviceAddress baseAddress;
    VkDeviceSize size;
    VkDeviceAddressBindingTypeEXT bindingType;
} VkDeviceAddressBindingCallbackDataEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkDeviceAddressBindingFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagBitsEXT.html) specifying additional information about the binding event that caused the callback to be called.
- `baseAddress` is a GPU-accessible virtual address identifying the start of a region of the virtual address space associated with a Vulkan object, as identified by the `pObjects` member of [VkDebugUtilsMessengerCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html).
- `size` is the size in bytes of a region of GPU-accessible virtual address space.
- `bindingType` is a [VkDeviceAddressBindingTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html) specifying the type of binding event that caused the callback to be called.

## Description

If the [`reportAddressBinding`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-reportAddressBinding) feature is enabled and the implementation binds or unbinds a region of virtual address space associated with a Vulkan object, the implementation **must** submit a debug message with the following properties:

- `messageSeverity` equal to [VK\_DEBUG\_UTILS\_MESSAGE\_SEVERITY\_INFO\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageSeverityFlagBitsEXT.html)
- `messageTypes` equal to [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_DEVICE\_ADDRESS\_BINDING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html)
- `VkDebugUtilsMessengerCallbackDataEXT`::`pObjects` **must** identify the associated Vulkan object
- `VkDeviceAddressBindingCallbackDataEXT` **must** be included in the `pNext` chain of `VkDebugUtilsMessengerCallbackDataEXT`

These debug messages **must** be emitted both for GPU virtual address space regions that are explicitly bound to a Vulkan object via the `vkBind`\*Memory/`vkBind`\*Memory2 functions, and for those that are implicitly generated via memory allocation or importing external memory.

An implementation **may** report binding events associated with a Vulkan object via `VkDebugUtilsMessengerEXT` prior to the object becoming visible to an application via other Vulkan commands. For example, object creation functions **may** report binding events that occur during an object’s creation. In such cases, `VkDeviceAddressBindingCallbackDataEXT`::`flags` **must** include [VK\_DEVICE\_ADDRESS\_BINDING\_INTERNAL\_OBJECT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagBitsEXT.html).

Object handles reported in this manner are not [valid object handles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-validusage-handles), and **must** not be used as an input parameter to any Vulkan command.

Any valid object handle returned by an object creation function **must** match the handle specified via any previously reported binding events associated with the object’s creation.

## See Also

[VK\_EXT\_device\_address\_binding\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_address_binding_report.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceAddressBindingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingFlagsEXT.html), [VkDeviceAddressBindingTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressBindingTypeEXT.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
