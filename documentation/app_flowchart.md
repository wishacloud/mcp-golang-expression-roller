flowchart TD
    Start[User visits app]  
    Start --> Login[Redirect to login page]  
    Login --> Dashboard[Protected Dashboard]  
    Dashboard --> Input[User enters expression]  
    Input --> Calculate[Click Calculate button]  
    Calculate --> APIRoute[POST to api mcp calculate]  
    APIRoute --> Validate[Validate user session]  
    Validate --> CallService[Server to server call to Golang service]  
    CallService --> GolangService[Golang MCP Service]  
    GolangService --> Result[Return calculation result]  
    Result --> APIRoute  
    APIRoute --> UIUpdate[Forward result to UI]  
    UIUpdate --> Display[Update UI with result]  