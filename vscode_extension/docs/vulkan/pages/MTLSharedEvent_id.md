[**MTLSharedEvent_id**](https://docs.vulkan.org/refpages/latest/refpages/source/MTLSharedEvent_id.html) — Metal MTLSharedEvent type reference

The type `id<MTLSharedEvent>` is defined in Apple’s Metal framework, but to remove an unnecessary compile time dependency, an incomplete type definition of [MTLSharedEvent\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLSharedEvent_id.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_objects
#ifdef __OBJC__
@protocol MTLSharedEvent;
typedef __unsafe_unretained id<MTLSharedEvent> MTLSharedEvent_id;
#else
typedef void* MTLSharedEvent_id;
#endif
```

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html)
